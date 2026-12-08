package dto

type TutorialSetStepRequest struct {
	TutorialID FlexInt `json:"tutorial_id"`
}

type TutorialSetStepResponse struct {
	Result bool `json:"result"`
}
