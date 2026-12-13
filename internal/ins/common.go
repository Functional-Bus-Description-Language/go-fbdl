package ins

import (
	"fmt"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/token"
)

const propAlreadySetMsg string = "%s: cannot set '%s' property as it is already set in one of ancestor types"
const propConflictMsg string = "%s: cannot set '%s' property because '%s' property is already set in one of ancestor types"
const funcWithNameAlreadyInstMsg string = "cannot instantiate '%s', functionality with such name is already instantiated in one of ancestor types"

func makeFunctionality(typeChain []parser.Functionality) (fn.Func, error) {
	// Instantiation is always the last one in the type chain.
	inst := typeChain[len(typeChain)-1]

	name := inst.Name()
	doc := inst.Doc()
	isArray := false
	count := int64(1)

	if inst.IsArray() {
		isArray = true
		v, err := inst.Count().Eval()

		if v.Type() != "integer" {
			return fn.Func{}, fmt.Errorf("size of array must be of 'integer' type, current type '%s'", v.Type())
		}

		if err != nil {
			return fn.Func{}, err
		}
		count = int64(v.(types.Int))
		if count < 0 {
			return fn.Func{}, token.Error{
				Msg:  fmt.Sprintf("functionality '%s' has negative array size %d", inst.Name(), count),
				Toks: []token.Token{inst.Tok()},
			}
		}
		if count == 0 {
			return fn.Func{}, token.Error{
				Msg:  fmt.Sprintf("functionality '%s' has zero array size", name),
				Toks: []token.Token{inst.Tok()},
			}
		}
	}

	return fn.Func{
		Name:    name,
		Doc:     doc,
		IsArray: isArray,
		Count:   count,
	}, nil
}

// processValue processes the '*-value' property.
// If the value is BitStr, it checks whether its width is not greater than the width.
// If the value is Int, it tries to convert it to the BitStr with width of width argument.
func processValue(v types.Value, width int64) (types.BitStr, error) {
	dflt := types.BitStr("")

	if bs, ok := v.(types.BitStr); ok {
		if bs.BitWidth() > width {
			return dflt, fmt.Errorf(
				"width of bit string (%d) is greater than value of 'width' property (%d)",
				bs.BitWidth(), width,
			)
		}
		dflt = bs
	}
	if i, ok := v.(types.Int); ok {
		bs, err := types.BitStrFromInt(i, width)
		if err != nil {
			return dflt, err
		}
		dflt = bs
	}

	return dflt, nil
}
