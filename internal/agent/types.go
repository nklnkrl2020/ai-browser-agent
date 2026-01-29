package agent

type Action struct{
	Type string
	Target string
	Value string
	Reason string
}

type Element struct {
    Type string // кнопки, ссылки, инпуты
    Text string
}

type Observation struct {
    Title    string
    URL      string
    Elements []Element
    Text     string
}