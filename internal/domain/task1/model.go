package task1

type PartUsageInfo struct {
	PartName        string `json:"part_name"`
	OperationNum    int64  `json:"operation_num"`
	PartType        string `json:"part_type"`
	QuantityPerOper int64  `json:"quantity_per_oper"`
}
