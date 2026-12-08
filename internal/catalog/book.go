package catalog

type Book struct {
	ISBN      string
	Title     string
	Year      int
	Copies    int
	Available int
}

type Member struct {
	ID   int
	Name string
}
