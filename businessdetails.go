package ocpi230http

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

const (
	nameField      = "name"
	websiteField   = "website"
	logoField      = "logo"
	thumbnailField = "thumbnail"
	categoryField  = "category"
	typeField      = "type"
	widthField     = "width"
	heightField    = "height"

	ciStringSection = "Types, CiString"
)

// readBusinessDetails reads a BusinessDetails.
func readBusinessDetails(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (types.BusinessDetails, bool) {
	obj, ok := dec.openObject(
		path, raw, "BusinessDetails", "Locations, BusinessDetails class",
	)
	if !ok {
		return types.BusinessDetails{}, false
	}

	return build(obj, types.BusinessDetailsFields{
		Name: required(
			obj, nameField,
			textOf("string(100)", "Types, string", types.NewString100),
		),
		Website: optional(obj, websiteField, readURL),
		Logo:    optional(obj, logoField, readImage),
	}, types.NewBusinessDetails)
}

// writeBusinessDetails writes a BusinessDetails.
func writeBusinessDetails(buf []byte, value types.BusinessDetails) []byte {
	obj := startObject(buf)
	writeRequired(obj, nameField, value.Name(), appendString)
	writeOptional(obj, websiteField, value.Website(), appendString)
	writeOptional(obj, logoField, value.Logo(), writeImage)

	return obj.end()
}

// readImage reads an Image.
func readImage(
	dec *decoder,
	path string,
	raw json.RawMessage,
) (types.Image, bool) {
	obj, ok := dec.openObject(path, raw, "Image", "Locations, Image class")
	if !ok {
		return types.Image{}, false
	}

	return build(obj, types.ImageFields{
		Url:       required(obj, urlField, readURL),
		Thumbnail: optional(obj, thumbnailField, readURL),
		Category: required(
			obj, categoryField,
			textOf(
				"ImageCategory", "Locations, ImageCategory OpenEnum",
				types.ParseImageCategory,
			),
		),
		Type: required(
			obj, typeField,
			textOf("CiString(4)", ciStringSection, types.NewCiString4),
		),
		Width:  optional(obj, widthField, readInt),
		Height: optional(obj, heightField, readInt),
	}, types.NewImage)
}

// writeImage writes an Image.
func writeImage(buf []byte, value types.Image) []byte {
	obj := startObject(buf)
	writeRequired(obj, urlField, value.Url(), appendString)
	writeOptional(obj, thumbnailField, value.Thumbnail(), appendString)
	writeRequired(obj, categoryField, value.Category(), appendString)
	writeRequired(obj, typeField, value.Type(), appendString)
	writeOptional(obj, widthField, value.Width(), appendInt)
	writeOptional(obj, heightField, value.Height(), appendInt)

	return obj.end()
}
