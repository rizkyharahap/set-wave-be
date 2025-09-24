package dto

type TrainingResponse struct {
	ID           string `json:"id" example:"8c4a2d27-56e2-4ef3-8a6e-43b812345abc"`
	CategoryCode string `json:"categoryCode" example:"BREASTSTROKE"`
	Level        string `json:"level" example:"beginner"`
	Name         string `json:"name" example:"Breaststroke Basics"`
	Descriptions string `json:"descriptions" example:"Short description about this training"`
	Time         string `json:"time" example:"10-15 min"`
	Calories     int    `json:"calories" example:"120"`
	ThumbnailURL string `json:"thumbnailUrl" example:"https://cdn.example.com/thumbs/breaststroke.png"`
	VideoURL     string `json:"videoUrl" example:"https://cdn.example.com/videos/breaststroke.mp4"`
	Content      string `json:"content" example:"<p>HTML content here</p>"`
}

type TrainingItemResponse struct {
	ID           string `json:"id" example:"8c4a2d27-56e2-4ef3-8a6e-43b812345abc"`
	Level        string `json:"level" example:"beginner"`
	Name         string `json:"name" example:"Breaststroke Basics"`
	Descriptions string `json:"descriptions" example:"Short description about this training"`
	ThumbnailURL string `json:"thumbnailUrl" example:"https://cdn.example.com/thumbs/breaststroke.png"`
}
