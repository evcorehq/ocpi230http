package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"strings"
	"unicode"
)

// fieldsOf returns the fields of list, the struct that a constructor takes.
func fieldsOf(list *doc.Type) ([]field, error) {
	var (
		fields []field
		errs   []error
	)

	for node := range ast.Preorder(list.Decl) {
		declared, isField := node.(*ast.Field)
		if isField {
			found, err := fieldOf(declared)
			fields = append(fields, found)
			errs = append(errs, err)
		}
	}

	if fields == nil {
		return nil, fmt.Errorf("%w: %s has no field", errSource, list.Name)
	}

	return fields, errors.Join(errs...)
}

// fieldOf returns the field that source declares.
func fieldOf(source *ast.Field) (field, error) {
	var name string
	for _, each := range source.Names {
		name = each.Name
	}

	comment := strings.Join(strings.Fields(source.Doc.Text()), " ")
	result := field{
		goName: name, jsonName: jsonName(name), typeName: "", cardinality: "",
	}

	if !strings.HasPrefix(comment, name+" is "+result.jsonName+", ") {
		return result, fmt.Errorf(
			"%w: the comment of %s does not start with its JSON name %s",
			errSource, name, result.jsonName,
		)
	}

	var element ast.Expr

	switch shape := source.Type.(type) {
	case *ast.StarExpr:
		element, result.cardinality = shape.X, "Optional"
	case *ast.ArrayType:
		element, result.cardinality = shape.Elt, listCardinality(comment)
	default:
		element, result.cardinality = shape, "Required"
	}

	named, isNamed := element.(*ast.Ident)
	if !isNamed || result.cardinality == "" {
		return result, fmt.Errorf(
			"%w: %s has no clear type or cardinality", errSource, name,
		)
	}

	result.typeName = named.Name

	return result, nil
}

// listCardinality returns the cardinality of a list from the comment of its
// field, or an empty string if the comment does not tell.
func listCardinality(comment string) string {
	// The description of the spec follows the colon. It can hold any words.
	summary, _, _ := strings.Cut(comment, ":")

	switch {
	case strings.HasSuffix(summary, "can be empty"):
		return "OptionalList"
	case strings.HasSuffix(summary, "a list with at least one item"):
		return "RequiredList"
	default:
		return ""
	}
}

// jsonName returns the JSON name of the field name: PostalCode is
// "postal_code".
func jsonName(name string) string {
	var text []rune

	for _, char := range name {
		if text != nil && unicode.IsUpper(char) {
			text = append(text, '_')
		}

		text = append(text, unicode.ToLower(char))
	}

	return string(text)
}
