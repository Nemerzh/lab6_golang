package calc

import "math"

// Calculate31 обчислює n * P_н (кількість ЕП × номінальна потужність).
func Calculate31(numberOfEP int, nominalPower float64) float64 {
	return float64(numberOfEP) * nominalPower
}

// Input збирає всі вхідні дані форми.
type Input struct {
	NominalEfficCoefEP float64   // η_н
	LoadPowerCoef     float64   // cos φ
	LoadVoltage       float64   // U_н, кВ
	NumberOfEP        [10]int   // n, шт (1..10)
	NominalPowerOfEP  [10]float64 // P_н, кВт (1..10)
	CoefUsing         [10]float64 // K_в (1..10)
	ReactivePowerCoef [9]float64  // tg φ (1..9)
}

// Result містить усі результати розрахунків.
type Result struct {
	Results31                        []float64 `json:"results_3_1"`
	ResultsEPCount                   int      `json:"results_ep_count"`
	ResultsCount31First8             float64  `json:"results_count_3_1_first_8"`
	ResultsCount41                   float64  `json:"results_count_4_1"`
	Result41List                     []float64 `json:"result_4_1_list"`
	Result41Sum                      float64  `json:"result_4_1_sum"`
	ResultMultOnReactivePowerCoefs   []float64 `json:"result_mult_on_reactive_power_coefs"`
	SumMultOnReactivePower           float64  `json:"sum_mult_on_reactive_power"`
	ResultPowNumberEPMultOnNominal   []float64 `json:"result_pow_number_ep_mult_on_nominal_power"`
	SumPowNumberEPMultOnNominalPower float64  `json:"sum_pow_number_ep_mult_on_nominal_power"`
	Result42                         int      `json:"result_4_2"`
	Result43                         float64  `json:"result_4_3"`
	Result44                         float64  `json:"result_4_4"`
	Result45                         float64  `json:"result_4_5"`
	Result46                         float64  `json:"result_4_6"`
	Result47                         float64  `json:"result_4_7"`
	ResultList32                     []float64 `json:"result_list_3_2"`
	Result61                         float64  `json:"result_6_1"`
	Result62                         float64  `json:"result_6_2"`
	Result63                         float64  `json:"result_6_3"`
	Result64                         float64  `json:"result_6_4"`
	Result65                         float64  `json:"result_6_5"`
	Result66                         float64  `json:"result_6_6"`
	Result67                         float64  `json:"result_6_7"`
}

const sqrt3 = 1.7320508075688772

// Compute виконує всі розрахунки за вхідними даними.
func Compute(in Input) Result {
	results31 := make([]float64, 10)
	for i := 0; i < 10; i++ {
		results31[i] = Calculate31(in.NumberOfEP[i], in.NominalPowerOfEP[i])
	}

	var resultsCount31First8 float64
	for i := 0; i < 8; i++ {
		resultsCount31First8 += results31[i]
	}

	resultList32 := make([]float64, 10)
	denom := sqrt3 * in.LoadVoltage * in.LoadPowerCoef * in.NominalEfficCoefEP
	for i := 0; i < 10; i++ {
		resultList32[i] = round(results31[i]/denom, 1)
	}

	var result41Sum float64
	for i := 0; i < 8; i++ {
		result41Sum += results31[i] * in.CoefUsing[i]
	}

	result41List := make([]float64, 10)
	for i := 0; i < 10; i++ {
		result41List[i] = round(results31[i]*in.CoefUsing[i], 1)
	}

	resultMultOnReactivePowerCoefs := make([]float64, 0, 9)
	for i := 0; i < 9; i++ {
		resultMultOnReactivePowerCoefs = append(resultMultOnReactivePowerCoefs,
			round(in.ReactivePowerCoef[i]*result41List[i], 2))
	}

	var sumMultOnReactivePower float64
	for i := 0; i < 8; i++ {
		sumMultOnReactivePower += resultMultOnReactivePowerCoefs[i]
	}

	resultPowNumberEPMultOnNominal := make([]float64, 10)
	for i := 0; i < 10; i++ {
		resultPowNumberEPMultOnNominal[i] = float64(in.NumberOfEP[i]) * math.Pow(in.NominalPowerOfEP[i], 2)
	}

	var sumPowNumberEPMultOnNominalPower float64
	for i := 0; i < 8; i++ {
		sumPowNumberEPMultOnNominalPower += resultPowNumberEPMultOnNominal[i]
	}

	result42 := int(math.Ceil(math.Pow(resultsCount31First8, 2) / sumPowNumberEPMultOnNominalPower))
	result43 := 1.25
	result44 := result43 * result41Sum
	result45 := result43 * round(sumMultOnReactivePower, 3)
	result46 := math.Sqrt(math.Pow(result44, 2) + math.Pow(result45, 2))
	result47 := result44 / in.LoadVoltage

	resultsEPCount := 0
	for i := 0; i < 8; i++ {
		resultsEPCount += in.NumberOfEP[i]
	}

	resultsCount41 := result41Sum / resultsCount31First8

	// Блок 6 (підсумок цеху) — константи з оригіналу
	result61 := 752.0 / 2330.0
	result62 := math.Pow(2330, 2) / 96388.0
	result63 := 0.7
	result64 := result63 * 752.0
	result65 := result63 * 657.0
	result66 := math.Sqrt(math.Pow(result64, 2) + math.Pow(result65, 2))
	result67 := result64 / in.LoadVoltage

	return Result{
		Results31:                        results31,
		ResultsEPCount:                   resultsEPCount,
		ResultsCount31First8:             resultsCount31First8,
		ResultsCount41:                   round(resultsCount41, 2),
		Result41List:                     result41List,
		Result41Sum:                      round(result41Sum, 2),
		ResultMultOnReactivePowerCoefs:   resultMultOnReactivePowerCoefs,
		SumMultOnReactivePower:           round(sumMultOnReactivePower, 0),
		ResultPowNumberEPMultOnNominal:   resultPowNumberEPMultOnNominal,
		SumPowNumberEPMultOnNominalPower: sumPowNumberEPMultOnNominalPower,
		Result42:                         result42,
		Result43:                         result43,
		Result44:                         round(result44, 2),
		Result45:                         round(result45, 2),
		Result46:                         round(result46, 2),
		Result47:                         round(result47, 2),
		ResultList32:                     resultList32,
		Result61:                         round(result61, 2),
		Result62:                         round(result62, 2),
		Result63:                         round(result63, 2),
		Result64:                         round(result64, 2),
		Result65:                         round(result65, 2),
		Result66:                         round(result66, 2),
		Result67:                         round(result67, 2),
	}
}

func round(x float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(x*pow) / pow
}
