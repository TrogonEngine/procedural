package procedural

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

// Cell indexes a square of the X/Z grid that spans X*size to (X+1)*size
// on X, and the same on Z.
type Cell struct{ X, Z int32 }

func (c Cell) less(d Cell) int {
	if c.Z != d.Z {
		return int(c.Z) - int(d.Z)
	}
	return int(c.X) - int(d.X)
}

const maxCells = 1 << 16

// Cells keeps the outputs of a plan per grid cell, so an edit regenerates
// only the cells it reaches. Each cell is evaluated on its own, with every
// call seeing the cell grown by the reach of the calls that consume it, so
// the result does not depend on how cells are scheduled. A Cells is not
// safe for concurrent use; Update runs its own workers.
type Cells struct {
	plan     *Plan
	seed     uint64
	size     int64
	min, max Cell
	consts   []Value
	need     []int64
	done     map[Cell][]Value
	dirty    map[Cell]bool
}

// Cells covers every cell of the given size that overlaps the X/Z area of
// region, up to 65,536 cells. All cells start dirty; call Update to evaluate them.
func (p *Plan) Cells(seed uint64, size int32, region Box) (*Cells, error) {
	if size < 1 {
		return nil, fmt.Errorf("cell size %d below 1", size)
	}
	if region.Min[0] >= region.Max[0] || region.Min[2] >= region.Max[2] {
		return nil, fmt.Errorf("empty region")
	}
	s := int64(size)
	c := &Cells{
		plan: p, seed: seed, size: s,
		min:    Cell{int32(floorDiv(int64(region.Min[0]), s)), int32(floorDiv(int64(region.Min[2]), s))},
		max:    Cell{int32(floorDiv(int64(region.Max[0])-1, s)), int32(floorDiv(int64(region.Max[2])-1, s))},
		consts: make([]Value, len(p.steps)),
		need:   make([]int64, len(p.steps)),
		done:   map[Cell][]Value{},
		dirty:  map[Cell]bool{},
	}
	// Each span fits in 32 unsigned bits, but their product can exceed MaxInt64.
	width := uint64(int64(c.max.X) - int64(c.min.X) + 1)
	depth := uint64(int64(c.max.Z) - int64(c.min.Z) + 1)
	if n := width * depth; n > maxCells {
		return nil, fmt.Errorf("%d cells, more than %d", n, maxCells)
	}
	for i := len(p.steps) - 1; i >= 0; i-- {
		st := p.steps[i]
		c.consts[i] = st.value
		if st.op == nil {
			continue
		}
		for _, in := range st.inputs {
			if spatial(p.steps[in].out) && !spatial(st.out) {
				return nil, fmt.Errorf("node %q: cells cannot split %s into %s", st.id, p.steps[in].out, st.out)
			}
			c.need[in] = max(c.need[in], min(c.need[i]+int64(st.op.Reach), math.MaxInt32))
		}
	}
	c.mark(c.dirty, math.MinInt64, math.MinInt64, math.MaxInt64, math.MaxInt64)
	return c, nil
}

func spatial(t Type) bool { return t == Points || t == Instances }

// Set replaces the value of a constant, named by its full path, and marks
// dirty the cells whose outputs it can change. Cells keeps v: do not modify
// its slices. The new value takes effect at the next Update.
func (c *Cells) Set(id string, v Value) error {
	i := slices.IndexFunc(c.plan.steps, func(st step) bool { return st.op == nil && st.id == id })
	if i < 0 {
		return fmt.Errorf("no constant %q in the plan", id)
	}
	if want := c.plan.steps[i].out; v.Type != want {
		return fmt.Errorf("constant %q holds %s, got %s", id, want, v.Type)
	}
	for cell := range c.affected(i, c.consts[i], v) {
		c.dirty[cell] = true
	}
	c.consts[i] = v
	return nil
}

// affected follows an edit of step i down to the outputs. Bounds, points
// and instances dirty the cells they touch, grown by each consumer's
// reach; anything that flows into a scalar or bounds dirties every cell.
func (c *Cells) affected(i int, old, v Value) map[Cell]bool {
	type area struct {
		all   bool
		cells map[Cell]bool
	}
	sets := make([]*area, len(c.plan.steps))
	first := &area{cells: map[Cell]bool{}}
	out := map[Cell]bool{}
	add := func(x0, z0, x1, z1 int32) {
		x, z := floorDiv(int64(x0), c.size), floorDiv(int64(z0), c.size)
		u, v := floorDiv(int64(x1), c.size), floorDiv(int64(z1), c.size)
		if x <= int64(c.max.X) && u >= int64(c.min.X) && z <= int64(c.max.Z) && v >= int64(c.min.Z) {
			c.mark(first.cells, x, z, u, v)
			return
		}
		// Edits outside the grid have no cell to propagate from. Mark
		// the edge cells whose input windows include the edit directly.
		r := c.need[i]
		c.mark(out, floorDiv(int64(x0)-r, c.size), floorDiv(int64(z0)-r, c.size),
			floorDiv(int64(x1)+r, c.size), floorDiv(int64(z1)+r, c.size))
	}
	switch v.Type {
	case Bounds:
		for _, b := range []Box{old.Box, v.Box} {
			if b.Min[0] < b.Max[0] && b.Min[2] < b.Max[2] {
				add(b.Min[0], b.Min[2], b.Max[0]-1, b.Max[2]-1)
			}
		}
	case Points:
		for _, p := range slices.Concat(old.Points, v.Points) {
			add(p.X, p.Z, p.X, p.Z)
		}
	case Instances:
		for _, p := range slices.Concat(old.Instances, v.Instances) {
			add(p.X, p.Z, p.X, p.Z)
		}
	default:
		first.all = true
	}
	sets[i] = first
	for j := i + 1; j < len(c.plan.steps); j++ {
		st := c.plan.steps[j]
		for _, in := range st.inputs {
			from := sets[in]
			if from == nil {
				continue
			}
			if sets[j] == nil {
				sets[j] = &area{cells: map[Cell]bool{}}
			}
			to := sets[j]
			if to.all || from.all || !spatial(st.out) {
				to.all = true
				continue
			}
			k := (int64(st.op.Reach) + c.size - 1) / c.size
			for cell := range from.cells {
				x, z := int64(cell.X), int64(cell.Z)
				c.mark(to.cells, x-k, z-k, x+k, z+k)
			}
		}
	}
	for _, slot := range c.plan.outputs {
		s := sets[slot]
		if s == nil {
			continue
		}
		if s.all || !spatial(c.plan.steps[slot].out) {
			c.mark(out, math.MinInt64, math.MinInt64, math.MaxInt64, math.MaxInt64)
			return out
		}
		for cell := range s.cells {
			out[cell] = true
		}
	}
	return out
}

// mark adds the covered cells from x0,z0 to x1,z1, inclusive.
func (c *Cells) mark(cells map[Cell]bool, x0, z0, x1, z1 int64) {
	x0, z0 = max(x0, int64(c.min.X)), max(z0, int64(c.min.Z))
	x1, z1 = min(x1, int64(c.max.X)), min(z1, int64(c.max.Z))
	for x := x0; x <= x1; x++ {
		for z := z0; z <= z1; z++ {
			cells[Cell{int32(x), int32(z)}] = true
		}
	}
}

// eval grows the cell by what each step must cover for its consumers.
func (c *Cells) eval(ctx context.Context, cell Cell) ([]Value, error) {
	clamp := func(v int64) int32 { return int32(max(math.MinInt32, min(math.MaxInt32, v))) }
	x, z := int64(cell.X)*c.size, int64(cell.Z)*c.size
	window := func(g int64) Box {
		return Box{
			Min: [3]int32{clamp(x - g), math.MinInt32, clamp(z - g)},
			Max: [3]int32{clamp(x + c.size + g), math.MaxInt32, clamp(z + c.size + g)},
		}
	}
	w := make([]Box, len(c.need))
	for i, g := range c.need {
		w[i] = window(g)
	}
	out, err := c.plan.eval(ctx, c.seed, c.consts, w)
	if err != nil {
		return nil, err
	}
	// A step may feed a neighbour-aware op and also be an output. Only
	// the op needs the extra points. Each output point belongs to one cell.
	for i, slot := range c.plan.outputs {
		if c.need[slot] > 0 {
			out[i] = clip(out[i], window(0))
		}
	}
	return out, nil
}

// Update evaluates the dirty cells on workers goroutines, or one per CPU
// when workers is below 1, starting with the dirty cells listed in first.
// It returns the cells it evaluated, in cell order. On any error, including
// cancellation, it discards all new work: the previous result stays in
// place and the cells stay dirty.
func (c *Cells) Update(ctx context.Context, workers int, first ...Cell) ([]Cell, error) {
	todo := make([]Cell, 0, len(c.dirty))
	queued := map[Cell]bool{}
	for _, cell := range first {
		if c.dirty[cell] && !queued[cell] {
			queued[cell] = true
			todo = append(todo, cell)
		}
	}
	for _, cell := range c.sorted(c.dirty) {
		if !queued[cell] {
			todo = append(todo, cell)
		}
	}
	if workers < 1 {
		workers = runtime.GOMAXPROCS(0)
	}
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	vals := make([][]Value, len(todo))
	var (
		next int64
		wg   sync.WaitGroup
		once sync.Once
		fail error
	)
	for range min(workers, len(todo)) {
		wg.Go(func() {
			for run.Err() == nil {
				i := int(atomic.AddInt64(&next, 1) - 1)
				if i >= len(todo) {
					return
				}
				v, err := c.eval(run, todo[i])
				if err != nil {
					once.Do(func() {
						fail = fmt.Errorf("cell %d,%d: %w", todo[i].X, todo[i].Z, err)
						cancel()
					})
					return
				}
				vals[i] = v
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if fail != nil {
		return nil, fail
	}
	for i, cell := range todo {
		c.done[cell] = vals[i]
		delete(c.dirty, cell)
	}
	slices.SortFunc(todo, Cell.less)
	return todo, nil
}

func (c *Cells) sorted(set map[Cell]bool) []Cell {
	out := make([]Cell, 0, len(set))
	for cell := range set {
		out = append(out, cell)
	}
	slices.SortFunc(out, Cell.less)
	return out
}

// At returns the outputs of one cell from the last complete update, or nil.
// Do not modify them.
func (c *Cells) At(cell Cell) []Value { return c.done[cell] }

// Result merges the last complete update in cell order: points and
// instances are concatenated row by row, other values are shared by all
// cells.
func (c *Cells) Result() []Value {
	out := make([]Value, len(c.plan.outputs))
	for i, slot := range c.plan.outputs {
		out[i].Type = c.plan.steps[slot].out
	}
	cells := make(map[Cell]bool, len(c.done))
	for cell := range c.done {
		cells[cell] = true
	}
	for _, cell := range c.sorted(cells) {
		for i, v := range c.done[cell] {
			switch v.Type {
			case Points:
				out[i].Points = append(out[i].Points, v.Points...)
			case Instances:
				out[i].Instances = append(out[i].Instances, v.Instances...)
			default:
				out[i] = v
			}
		}
	}
	return out
}
