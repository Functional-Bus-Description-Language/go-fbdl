package ins

import (
	"fmt"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/parser"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/token"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/util"
)

type statusDiary struct {
	atomicSet bool
	widthSet  bool
}

func insStatus(typeChain []parser.Functionality) (*fn.Status, error) {
	f, err := makeFunctionality(typeChain)
	if err != nil {
		return nil, err
	}
	st := fn.Status{}
	st.Func = f

	diary := statusDiary{}

	tci := typeChainIter(typeChain)
	for {
		typ, ok := tci()
		if !ok {
			break
		}
		err := applyStatusType(&st, typ, &diary)
		if err != nil {
			return nil, err
		}
	}

	fillStatusProps(&st, diary)

	return &st, nil
}

func applyStatusType(st *fn.Status, typ parser.Functionality, diary *statusDiary) error {
	for _, p := range typ.Props() {
		if err := util.IsValidProperty(p.Name, "status"); err != nil {
			return err
		}
		if err := checkProp(p); err != nil {
			return err
		}

		v, err := p.Value.Eval()
		if err != nil {
			return err
		}

		switch p.Name {
		case "atomic":
			if diary.atomicSet {
				return fmt.Errorf(propAlreadySetMsg, p.Loc(), "atomic")
			}
			st.Atomic = bool(v.(types.Bool))
			diary.atomicSet = true
		case "width":
			if diary.widthSet {
				return fmt.Errorf(propAlreadySetMsg, p.Loc(), "width")
			}
			st.Width = int64(v.(types.Int))
			diary.widthSet = true
		default:
			panic("should never happen")
		}
	}

	for _, sym := range typ.Symbols() {
		pi, ok := sym.(*parser.Inst)
		if !ok {
			continue
		}

		f := insFunctionality(sym.(parser.Functionality))
		err := checkInnerFuncType(f, st)
		if err != nil {
			return pi.NewError(
				token.Error{
					Msg:  fmt.Sprintf("%v", err),
					Toks: []token.Token{pi.Ast().Name},
				},
			)
		}
	}

	return nil
}

func fillStatusProps(st *fn.Status, diary statusDiary) {
	if !diary.atomicSet {
		st.Atomic = true
	}
	if !diary.widthSet {
		st.Width = busWidth
	}
}
