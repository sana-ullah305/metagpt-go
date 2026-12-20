package base

// BaseSerialization mirrors MetaGPT's BaseSerialization mixin.
// In Python this provided polymorphic pydantic serialization/deserialization.
// In Go, polymorphic decoding is typically handled by custom JSON unmarshaling;
// this type is a lightweight marker with helpers for module/class tagging.
type BaseSerialization struct {
	// ModuleClassName carries the fully-qualified type name when marshaled
	// in polymorphic contexts (Python: __module_class_name).
	ModuleClassName string `json:"__module_class_name,omitempty"`
}

// ModuleClassNameOf returns a module-qualified type name string.
func ModuleClassNameOf(module, class string) string {
	if module == "" {
		return class
	}
	return module + "." + class
}
