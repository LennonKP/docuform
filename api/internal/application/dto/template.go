package dto

type CreateTemplateDto struct {
	Name string `json:"name"`
	Html string `json:"html"`
	Json string `json:"json"`
}

type UpdateTemplateDto struct {
	Name string `json:"name"`
	Html string `json:"html"`
	Json string `json:"json"`
}
