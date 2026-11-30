package models

// Article описывает статью о музыке.
// Теги `json` нужны, чтобы потом отдавать это в API в правильном формате.
type Article struct {
	ID             int64  `json:"id"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	SeoDescription string `json:"seo_description"`
	Name           string `json:"name"`
	Text           string `json:"text"`
	ImgPath        string `json:"img_path"`
}
