package catalog

type Book struct {
	ID        int
	ISBN      string
	Title     string
	Author    string
	Year      int
	Genre     Genre
	Copies    int
	Available int
}

type Member struct {
	ID   int
	Name string
}
