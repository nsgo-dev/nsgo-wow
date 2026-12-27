package grid

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
)

// List resolves reusable title, filter, result and footer regions once per build.
func List() (map[string]string, error) {
	const width, height = 376, 342
	var refs [12]core.Ref
	rows := make([]core.Node, len(refs))
	for i := range refs {
		h := 22
		if i < 2 || i == 11 {
			h = 26
		}
		rows[i] = core.View{Ref: &refs[i], Style: core.Style{Height: core.Pt(core.Points(h))}}
	}
	size := core.Size{Width: width, Height: height}
	root := core.NewRoot(core.RootOptions{})
	defer root.Dispose()
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.Resize(size, core.Geometry{})
	tree.Mount(func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(width), Height: core.Pt(height), Gap: 4, Padding: core.All(10)}, Children: rows}
	})
	tree.Commit()
	out := map[string]string{"width": fmt.Sprint(width), "height": fmt.Sprint(height)}
	for i := range refs {
		b, ok := refs[i].Bounds()
		if !ok || b.Size.Width != width-20 || b.Origin.Y+b.Size.Height > height-10 {
			return nil, fmt.Errorf("list row %d: %+v", i, b)
		}
		out[fmt.Sprint(i)] = fmt.Sprint(b.Origin.Y)
	}
	return out, nil
}
