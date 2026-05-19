package rawg

type Game struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ListResponse struct {
	Results []Game `json:"results"`
}
