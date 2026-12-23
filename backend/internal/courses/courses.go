package courses

type Course struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Weeks int    `json:"weeks"`
}

func List() []Course {
	return []Course{
		{1, "DevOps", 16},
		{2, "Kubernetes", 8},
		{3, "Go Programming", 6},
	}
}
