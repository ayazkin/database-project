package parts

type Part struct {
	PartID    int64   `json:"part_id"`
	PartCode  string  `json:"part_code"`
	PartType  string  `json:"part_type"` // 'P' или 'S' и т.п.
	PartName  string  `json:"part_name"`
	Unit      string  `json:"unit"`
	PlanPrice float64 `json:"plan_price"`
}
