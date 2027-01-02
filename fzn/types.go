package fzn

// Predicate represents a FlatZinc predicate.
type Predicate struct {
	Identifier string      // Name of the predicate.
	Parameters []PredParam // List of parameters for the predicate.
}

// PredParam represents a parameter in a predicate.
type PredParam struct {
	Identifier string  // Name of the parameter.
	Array      *Array  // Optional array information.
	VarType    VarType // Variable type of the parameter (Unknown if none).
	ParType    ParType // Parameter type of the parameter (Unknown if none).
}

// ParamDeclaration represents a parameter declaration in FlatZinc.
type ParamDeclaration struct {
	Identifier string    // Name of the parameter.
	Type       ParType   // Type of the parameter.
	Array      *Array    // Optional array information.
	Literals   []Literal // List of literals associated with the parameter.
}

// ParType represents the type of a parameter in FlatZinc.
//
//go:generate stringer -type=ParType
type ParType int

// Supported FlatZinc parameter types.
const (
	ParTypeUnknown ParType = iota
	ParTypeInt
	ParTypeBool
	ParTypeFloat
	ParTypeSetOfInt
)

// VarDeclaration represents a variable declaration in FlatZinc.
type VarDeclaration struct {
	Identifier  string       // Name of the variable.
	Variable    Variable     // Variable information.
	Array       *Array       // Optional array information.
	Annotations []Annotation // List of annotations associated with the variable.
	Exprs       []BasicExpr  // List of basic expressions associated with the variable.
}

// Variable represents the type and optional domain of a FlatZinc variable.
type Variable struct {
	Type VarType // Type of the variable.

	// IntDomain holds the integer domain as inclusive ranges, if bounded,
	// uniformly for both range ("lo..hi") and discrete set ("{...}")
	// declarations (VarTypeInt and VarTypeSetOfInt). It is nil when
	// unbounded (e.g. "var int" or "var set of int") and non-nil empty for
	// an explicit empty domain ("{}").
	IntDomain []IntRange

	// FloatDomain holds the float domain as inclusive ranges, if bounded
	// (e.g. "var 0.0..1.0"). It is nil when unbounded (e.g. "var float")
	// and non-nil empty for an explicit empty domain ("{}").
	FloatDomain []FloatRange
}

// VarType represents the type of a variable in FlatZinc, mirroring ParType.
// Boundedness and domain values are stored on Variable.IntDomain and
// Variable.FloatDomain rather than in the type tag.
//
//go:generate stringer -type=VarType
type VarType int

// Supported FlatZinc variable types.
const (
	VarTypeUnknown VarType = iota
	VarTypeInt
	VarTypeBool
	VarTypeFloat
	VarTypeSetOfInt
)

// Constraint represents a FlatZinc constraint.
type Constraint struct {
	Identifier  string       // Name of the constraint.
	Expressions []Expr       // List of expressions (e.g. variable identifiers).
	Annotations []Annotation // List of annotations.
}

// Expr represents an expression in FlatZinc, which is either a single basic
// expression or an array of basic expressions.
type Expr struct {
	Expr  *BasicExpr  // Single basic expression
	Exprs []BasicExpr // List of basic expressions.
}

// SolveMethod represents the method to solve a FlatZinc model.
//
//go:generate stringer -type=SolveMethod
type SolveMethod int

// Supported FlatZinc solve methods.
const (
	SolveMethodSatisfy SolveMethod = iota
	SolveMethodMinimize
	SolveMethodMaximize
)

// SolveGoal represents the FlatZinc solve goal.
type SolveGoal struct {
	SolveMethod SolveMethod  // Method to solve the model.
	Objective   BasicExpr    // Objective expression for optimization.
	Annotations []Annotation // List of solve goal annotations.
}

// Annotation represents an annotation identifier or call with arguments.
// Args is nil for bare marker annotations (e.g. ":: output_var") and non-nil
// (possibly empty) for call annotations (e.g. ":: foo()" or ":: defines_var(x)").
type Annotation struct {
	Identifier string    // Name of the annotation.
	Args       []AnnExpr // Arguments for call annotations, nil for bare identifiers.
}

// AnnExpr represents a single annotation argument, which is either a scalar
// parameter (Param != nil) or an array of parameters (Params != nil).
type AnnExpr struct {
	Param  *AnnParam  // Single annotation parameter (nil for array arguments).
	Params []AnnParam // Array of annotation parameters (nil for scalar arguments).
}

// AnnParam represents an Annotation parameter. It can either be a Literal, a
// variable identifier, a string literal or nested annotation.
type AnnParam struct {
	Literal    *Literal    // Optional literal value.
	VarID      *string     // Optional variable identifier.
	StringLit  *string     // Optional string literal.
	Annotation *Annotation // Optional nested annotation.
}

// BasicExpr is either an identifier or a literal.
type BasicExpr struct {
	Identifier string  // Name of the basic expression.
	Literal    Literal // Literal value of the basic expression.
}

// Literal represents a literal in FlatZinc.
type Literal struct {
	Int      *int         // Optional integer value.
	Bool     *bool        // Optional boolean value.
	Float    *float64     // Optional float value.
	SetInt   *SetIntLit   // Optional set of integers.
	SetFloat *SetFloatLit // Optional set of floats.
}

// SetIntLit represents a FlatZinc set of integers as inclusive ranges.
type SetIntLit struct {
	// Ranges holds the elements as inclusive integer ranges. Discrete sets
	// such as {1, 2, 3, 5} are sorted and collapsed into disjoint ranges
	// [{1, 3}, {5, 5}]; an empty set "{}" is a non-nil empty slice.
	Ranges []IntRange
}

// SetFloatLit represents a FlatZinc set of floats as inclusive ranges.
type SetFloatLit struct {
	// Ranges holds the elements as inclusive float ranges. Discrete sets
	// such as {1.0, 2.0} are sorted and deduplicated into point ranges
	// [{1.0, 1.0}, {2.0, 2.0}]; an empty set "{}" is a non-nil empty slice.
	Ranges []FloatRange
}

// IntRange represents an inclusive range of integers [Min, Max].
type IntRange struct {
	Min, Max int
}

// FloatRange represents an inclusive range of floats [Min, Max].
type FloatRange struct {
	Min, Max float64
}

// Array represents an array with an optional index set.
type Array struct {
	IndexSet *IndexSet
}

// IndexSet is a range of integers from Start to End (inclusive).
type IndexSet struct {
	Start, End int
}

// Len returns the number of elements in the inclusive range [Start, End],
// or 0 if s is nil or empty (End < Start).
func (s *IndexSet) Len() int {
	if s == nil || s.End < s.Start {
		return 0
	}
	return s.End - s.Start + 1
}
