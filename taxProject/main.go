package main

import "taxPro/prices"

func main() {

	taxes := []float64{0, 0.07, 0.1, 0.15}

	for _, taxesVal := range taxes {

		priceJob := prices.NewTaxIncludeJob(taxesVal)
		priceJob.Process()

	}

}
