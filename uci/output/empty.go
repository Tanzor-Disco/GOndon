package output

type EmptyOutput struct{}

func (o EmptyOutput) GetOutput() string {
	return "Empty output string; should be ignored\n"
}
