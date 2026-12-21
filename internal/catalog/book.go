package catalog

type Book struct {
	ID        int    `json:"id"`
	ISBN      string `json:"isbn"`
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	Year      int    `json:"year,omitzero"`
	Genre     Genre  `json:"genre"`
	Copies    int    `json:"copies"`
	Available int    `json:"available"`
}

type Member struct {
	ID   int
	Name string
}
