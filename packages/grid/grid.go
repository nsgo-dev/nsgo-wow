package grid

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
)

// NSGo resolves a header plus up to eight equal-width groups. The Lua host
// crops unused columns and rows using the actual occupied slot bounds.
func Grid(width, columns int) (map[string]string, error) {
	const padding, gap, header, group, row = 5, 3, 24, 16, 44
	const height = padding*2 + header + group + 5*row + 6*gap
	refs := make([][6]core.Ref, columns)
	var children []core.Node
	for i := range refs {
		var slots []core.Node
		for j := range refs[i] {
			h := row
			if j == 0 {
				h = group
			}
			slots = append(slots, core.View{Ref: &refs[i][j], Style: core.Style{Height: core.Pt(core.Points(h))}})
		}
		children = append(children, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Gap: gap}, Children: slots})
	}
	size := core.Size{Width: core.Points(width), Height: height}
	view := core.View{Style: core.Style{Width: core.Pt(size.Width), Height: core.Pt(height), Padding: core.All(padding), Gap: gap}, Children: []core.Node{
		core.View{Style: core.Style{Height: core.Pt(header)}},
		core.View{Style: core.Style{Direction: core.Row, Gap: gap}, Children: children},
	}}
	root := core.NewRoot(core.RootOptions{})
	defer root.Dispose()
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.Resize(size, core.Geometry{})
	tree.Mount(func(*core.Scope) core.Node { return view })
	tree.Commit()
	var first core.Bounds
	var pitch core.Points

	for i := range refs {

		for j := range refs[i] {
			b, ok := refs[i][j].Bounds()
			if !ok || b.Size.Width < 90 || b.Size.Height <= 0 || b.Origin.X < 0 || b.Origin.Y < 0 || b.Origin.X+b.Size.Width > size.Width || b.Origin.Y+b.Size.Height > size.Height {
				return nil, fmt.Errorf("NSGo grid slot %d,%d: %+v", i, j, b)
			}
			if i == 0 && j == 0 {
				first = b
			}
			if i == 1 && j == 0 {
				pitch = b.Origin.X - first.Origin.X
			}
			y, h := first.Origin.Y, core.Points(group)
			if j > 0 {
				y += group + gap + core.Points((j-1)*(gap+row))
				h = row
			}
			if b.Origin.X != first.Origin.X+core.Points(i)*pitch || b.Origin.Y != y || b.Size.Width != first.Size.Width || b.Size.Height != h {
				return nil, fmt.Errorf("irregular NSGo grid at %d,%d", i, j)
			}
		}
	}
	// A uniform grid needs a single origin and two strides in Lua.
	return map[string]string{
		"x": fmt.Sprint(first.Origin.X), "y": fmt.Sprint(first.Origin.Y), "width": fmt.Sprint(first.Size.Width),
		"head": fmt.Sprint(group), "gap": fmt.Sprint(gap), "pitch": fmt.Sprint(pitch), "height": fmt.Sprint(row),
	}, nil
}
