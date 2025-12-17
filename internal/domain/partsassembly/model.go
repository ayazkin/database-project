package partsassembly

type Partsassembly struct {
	ProductCode     string `json:"product_code"`
	PartCode        string `json:"part_code"`
	OperationNum    int64  `json:"operation_num"`
	QuantityPerOper int64  `json:"quantity_per_oper"`
}
