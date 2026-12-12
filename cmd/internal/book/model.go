package book

type Author struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Born	  string `json:"born"`
	Country   string `json:"country"`
}

type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author Author `json:"author"`
}


