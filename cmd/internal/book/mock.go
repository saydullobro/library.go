package book

func NewMockBooks() []Book {
	return []Book{
		{
			ID:    "1",
			Title: "The Great Gatsby",
			Author: Author{
				FirstName: "F. Scott",
				LastName:  "Fitzgerald",
				Born:      "1896-09-24",
				Country:   "United States",
			},
		},
		{
			ID:    "2",
			Title: "War and Peace",
			Author: Author{
				FirstName: "Leo",
				LastName:  "Tolstoy",
				Born:      "1828-09-09",
				Country:   "Russia",
			},
		},
		{
			ID:    "3",
			Title: "1984",
			Author: Author{
				FirstName: "George",
				LastName:  "Orwell",
				Born:      "1903-06-25",
				Country:   "United Kingdom",
			},
		},
	}
}