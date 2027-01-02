package fzn

// BaseHandler is a no-op [Handler] implementation intended to be embedded by
// handlers that only need to override a subset of callbacks.
type BaseHandler struct{}

var _ Handler = BaseHandler{}

func (BaseHandler) HandlePredicate(Predicate) error   { return nil }
func (BaseHandler) HandleParam(Param) error           { return nil }
func (BaseHandler) HandleParamArray(ParamArray) error { return nil }
func (BaseHandler) HandleVar(Var) error               { return nil }
func (BaseHandler) HandleVarArray(VarArray) error     { return nil }
func (BaseHandler) HandleConstraint(Constraint) error { return nil }
func (BaseHandler) HandleSolveGoal(SolveGoal) error   { return nil }
