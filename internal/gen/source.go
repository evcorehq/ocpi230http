// Package gen generates the functions that read and write the JSON of the
// classes of ocpi230types.
//
// Everything comes from the source of ocpi230types, which describes each field
// in the same way:
//
//	// PostalCode is postal_code, string(10), optional: "..."
//	PostalCode *String10
//
// The Go type gives the cardinality 1 or "?". The comment gives the name in the
// JSON text, and tells a list that can be empty from one that cannot. The
// generator stops if a comment does not follow this form.
package gen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"
	"strings"
)

const typesModule = "github.com/evcorehq/ocpi230types"

// errSource is returned if the source of ocpi230types does not have the form
// that the generator needs.
var errSource = errors.New("unexpected source")

// kind says how the JSON of a type is read and written.
type kind int

const (
	// kindText is a JSON string, such as a CiString, a DateTime or an enum.
	kindText kind = iota
	// kindClass is a JSON object.
	kindClass
	// kindBuiltIn is a type that jsonvalue.go reads: Number, int and bool.
	kindBuiltIn
)

// typeInfo describes a type of ocpi230types.
type typeInfo struct {
	name string
	kind kind
	// specName is the name of the type in the spec, such as "CiString(36)".
	specName string
	// section is the section of the spec that defines the type.
	section string
	// constructor is the function that creates a value.
	constructor string
	// fields holds the fields of a class, in the order of the spec.
	fields []field
}

// field describes a field of a class.
type field struct {
	goName   string
	jsonName string
	typeName string
	// cardinality is the start of the names of the functions that read the
	// field and write it: "Required", "Optional", "RequiredList" or
	// "OptionalList".
	cardinality string
}

// parseSource returns the documentation of each type in source, by name.
func parseSource(source fs.FS) (map[string]*doc.Type, error) {
	set := token.NewFileSet()

	files, err := parseFiles(set, source)
	if err != nil {
		return nil, err
	}

	docs, err := doc.NewFromFiles(set, files, typesModule)
	if err != nil {
		return nil, fmt.Errorf("read the comments: %w", err)
	}

	declared := make(map[string]*doc.Type, len(docs.Types))
	for _, each := range docs.Types {
		declared[each.Name] = each
	}

	return declared, nil
}

// parseFiles parses each Go file in source that is not a test.
func parseFiles(set *token.FileSet, source fs.FS) ([]*ast.File, error) {
	paths, err := fs.Glob(source, "*.go")
	if err != nil {
		return nil, fmt.Errorf("list the source: %w", err)
	}

	paths = slices.DeleteFunc(paths, func(path string) bool {
		return strings.HasSuffix(path, "_test.go")
	})
	files := make([]*ast.File, len(paths))

	for index, path := range paths {
		text, err := fs.ReadFile(source, path)
		if err != nil {
			return nil, fmt.Errorf("read the source: %w", err)
		}

		files[index], err = parser.ParseFile(
			set, path, text, parser.ParseComments|parser.SkipObjectResolution,
		)
		if err != nil {
			return nil, fmt.Errorf("parse the source: %w", err)
		}
	}

	return files, nil
}

// find returns the types in names and every type that they use, by name. source
// is the folder of ocpi230types.
func find(source fs.FS, names []string) (map[string]typeInfo, error) {
	declared, err := parseSource(source)
	if err != nil {
		return nil, err
	}

	found := map[string]typeInfo{}
	for _, name := range names {
		err = errors.Join(err, collect(declared, name, found))
	}

	return found, err
}

// collect adds the type name, and every type that it uses, to found. No class
// of the spec holds itself, so this ends.
func collect(
	declared map[string]*doc.Type, name string, found map[string]typeInfo,
) error {
	info, err := describe(declared, name)
	if err != nil {
		return err
	}

	found[name] = info

	for _, each := range info.fields {
		err = errors.Join(err, collect(declared, each.typeName, found))
	}

	return err
}

// describe returns the description of the type name, one of types.
func describe(types map[string]*doc.Type, name string) (typeInfo, error) {
	info := typeInfo{
		name: name, kind: kindBuiltIn, specName: "", section: "",
		constructor: "", fields: nil,
	}

	if slices.Contains([]string{"Number", "int", "bool"}, name) {
		return info, nil
	}

	declared, isDeclared := types[name]
	if !isDeclared {
		return info, fmt.Errorf("%w: there is no type %s", errSource, name)
	}

	info.kind = kindText
	info.specName = specName(name)
	info.constructor = "New" + name

	for _, function := range declared.Funcs {
		if function.Name == "Parse"+name {
			info.constructor = function.Name
		}
	}

	info.section = sectionOf(declared.Doc)
	if info.section == "" {
		return info, fmt.Errorf("%w: %s names no section", errSource, name)
	}

	list, isClass := types[name+"Fields"]
	if !isClass {
		return info, nil
	}

	var err error

	info.kind = kindClass
	info.fields, err = fieldsOf(list)

	return info, err
}

// specName returns the name in the spec of the Go type name: String10 is
// "string(10)", CiString4 is "CiString(4)", and an enum has the same name.
func specName(name string) string {
	base := strings.TrimRight(name, "0123456789")
	length := strings.TrimPrefix(name, base)

	switch base {
	case "String":
		base = "string"
	case "CiString":
	default:
		return name
	}

	if length == "" {
		return base
	}

	return base + "(" + length + ")"
}

// sectionOf returns the section that text, the comment of a type, names, such
// as "Locations, EVSE class". It returns an empty string if there is none.
func sectionOf(text string) string {
	_, after, _ := strings.Cut(text, "Spec: OCPI 2.3.0 Edition 2, ")

	section, _, ended := strings.Cut(after, ".")
	if !ended {
		return ""
	}

	return strings.Join(strings.Fields(section), " ")
}
