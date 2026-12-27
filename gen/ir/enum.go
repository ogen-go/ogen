package ir

type EnumVariant struct {
	Name        string
	Value       any
	Description string
}

// GoDoc returns the documentation of the variant constant.
func (v *EnumVariant) GoDoc() []string {
	return prettyDoc(v.Description, "")
}

func (v *EnumVariant) ValueGo() string {
	return PrintGoValue(v.Value)
}
