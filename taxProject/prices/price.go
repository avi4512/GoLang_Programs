package prices

import "fmt"

type TaxIncludedJob struct {
	TaxRate         float64
	InputPrices     []float64
	TaxIncludePrice map[string]float64
}

func NewTaxIncludeJob(taxRate float64) TaxIncludedJob {

	return TaxIncludedJob{
		TaxRate:     taxRate,
		InputPrices: []float64{10, 20, 30},
	}
}

func (tij TaxIncludedJob) Process() {
	result := make(map[string]float64)

	for _, priceVal := range tij.InputPrices {
		result[fmt.Sprintf("%.2f", priceVal)] = priceVal * (1 + tij.TaxRate)
	}
	fmt.Println(result)

}
