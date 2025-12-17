package handlers

type partRequest struct {
	PartCode  string  `json:"part_code"`
	PartType  string  `json:"part_type"`
	PartName  string  `json:"part_name"`
	Unit      string  `json:"unit"`
	PlanPrice float64 `json:"plan_price"`
}
