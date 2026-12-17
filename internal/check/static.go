package check

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
)

type placedStatic struct {
	*fn.Static
	group *fn.Group
}

func (s placedStatic) name() string {
	if s.group != nil {
		return s.group.Name + "." + s.Name
	}
	return s.Name
}

func checkStaticReadValues(block *fn.Block) error {
	var statics []placedStatic
	add := func(group *fn.Group, members []*fn.Static) {
		for _, s := range members {
			if s.Access.RegCount > 0 && s.Access.ItemWidth > 0 {
				statics = append(statics, placedStatic{s, group})
			}
		}
	}

	add(nil, block.Statics)
	for _, group := range block.Groups {
		add(group, group.Statics)
	}

	slices.SortStableFunc(statics, func(a, b placedStatic) int {
		return cmp.Compare(a.Access.StartAddr, b.Access.StartAddr)
	})

	for i, left := range statics {
		for _, right := range statics[i+1:] {
			if right.Access.StartAddr > left.Access.EndAddr {
				break
			}
			if left.ReadValue == "" && right.ReadValue == "" {
				continue
			}
			if left.group != nil && left.group == right.group {
				continue
			}
			return fmt.Errorf(
				"'%s.%s' and '%s.%s' cannot share register %d because at least one has 'read-value' set, put them in the same group if this is intended",
				block.Name, left.name(), block.Name, right.name(), right.Access.StartAddr,
			)
		}
	}

	return nil
}
