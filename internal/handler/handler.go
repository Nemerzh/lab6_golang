package handler

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"pw6/internal/calc"
)

// Calculator обслуговує веб-калькулятор електричних навантажень.
type Calculator struct {
	Tmpl   *template.Template
	CalcFn func(calc.Input) calc.Result
}

// ServeHTTP реалізує http.Handler: GET — сторінка, POST — розрахунок (JSON).
func (c *Calculator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/submit" {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		c.servePage(w, r)
	case http.MethodPost:
		c.serveSubmit(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

const calculatorTemplateName = "calculator.html"

func (c *Calculator) servePage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := c.Tmpl.ExecuteTemplate(w, calculatorTemplateName, nil); err != nil {
		log.Printf("template execute: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (c *Calculator) serveSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("serveSubmit panic: %v", rec)
			writeJSONError(w, "розрахунок не вдався: некоректні дані (уникніть нульових значень)", http.StatusInternalServerError)
		}
	}()

	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "invalid form", http.StatusBadRequest)
		return
	}

	in, err := parseFormInput(r)
	if err != nil {
		writeJSONErrors(w, err.Error(), http.StatusBadRequest)
		return
	}
	applyDefaults(&in)

	if err := validateInput(in); err != nil {
		writeJSONErrors(w, err.Error(), http.StatusBadRequest)
		return
	}

	fn := c.CalcFn
	if fn == nil {
		fn = calc.Compute
	}
	res := fn(in)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Printf("json encode: %v", err)
		writeJSONError(w, "internal error", http.StatusInternalServerError)
	}
}

// Значення за замовчуванням для рядків таблиці (відповідають initial у Django-формі).
var (
	defaultNumberOfEP       = [10]int{4, 2, 4, 1, 1, 1, 2, 1, 2, 2}
	defaultNominalPowerOfEP = [10]float64{20, 14, 42, 36, 20, 40, 32, 20, 100, 120}
	defaultCoefUsing        = [10]float64{0.15, 0.12, 0.15, 0.3, 0.5, 0.2, 0.2, 0.65, 0.2, 0.8}
	defaultReactivePowerCoef = [9]float64{1.33, 1, 1.33, 1.52, 0.75, 1, 1, 0.75, 3}
)

// applyDefaults підставляє типові значення для порожніх/нульових полей (як initial у Django-формі).
func applyDefaults(in *calc.Input) {
	if in.NominalEfficCoefEP == 0 {
		in.NominalEfficCoefEP = 0.92
	}
	if in.LoadPowerCoef == 0 {
		in.LoadPowerCoef = 0.9
	}
	if in.LoadVoltage == 0 {
		in.LoadVoltage = 0.38
	}
	for i := 0; i < 10; i++ {
		if in.NumberOfEP[i] == 0 || in.NominalPowerOfEP[i] == 0 {
			in.NumberOfEP[i] = defaultNumberOfEP[i]
			in.NominalPowerOfEP[i] = defaultNominalPowerOfEP[i]
		}
		if in.CoefUsing[i] == 0 {
			in.CoefUsing[i] = defaultCoefUsing[i]
		}
	}
	for i := 0; i < 9; i++ {
		if in.ReactivePowerCoef[i] == 0 {
			in.ReactivePowerCoef[i] = defaultReactivePowerCoef[i]
		}
	}
}

func validateInput(in calc.Input) error {
	if in.LoadVoltage == 0 {
		return &validationError{"напруга U_н не може бути нулем"}
	}
	if in.NominalEfficCoefEP == 0 || in.LoadPowerCoef == 0 {
		return &validationError{"коефіцієнти η_н та cos φ повинні бути більшими за 0"}
	}
	var sum31First8 float64
	var sumPowFirst8 float64
	for i := 0; i < 8; i++ {
		sum31First8 += float64(in.NumberOfEP[i]) * in.NominalPowerOfEP[i]
		sumPowFirst8 += float64(in.NumberOfEP[i]) * in.NominalPowerOfEP[i] * in.NominalPowerOfEP[i]
	}
	if sum31First8 == 0 {
		return &validationError{"сума n·P_н для перших 8 рядків не може бути нулем"}
	}
	if sumPowFirst8 == 0 {
		return &validationError{"сума n·P_н² для перших 8 рядків не може бути нулем"}
	}
	return nil
}

type validationError struct{ msg string }

func (e *validationError) Error() string { return e.msg }

func parseFormInput(r *http.Request) (calc.Input, error) {
	getFloat := func(key string) (float64, error) {
		s := r.FormValue(key)
		if s == "" {
			return 0, nil
		}
		return strconv.ParseFloat(s, 64)
	}
	getInt := func(key string) (int, error) {
		s := r.FormValue(key)
		if s == "" {
			return 0, nil
		}
		return strconv.Atoi(s)
	}

	var in calc.Input
	var err error

	in.NominalEfficCoefEP, err = getFloat("nominal_effic_coef_ep")
	if err != nil {
		return in, err
	}
	in.LoadPowerCoef, err = getFloat("load_power_coef")
	if err != nil {
		return in, err
	}
	in.LoadVoltage, err = getFloat("load_voltage")
	if err != nil {
		return in, err
	}

	for i := 1; i <= 10; i++ {
		in.NumberOfEP[i-1], err = getInt("number_of_ep" + strconv.Itoa(i))
		if err != nil {
			return in, err
		}
		in.NominalPowerOfEP[i-1], err = getFloat("nominal_power_of_ep" + strconv.Itoa(i))
		if err != nil {
			return in, err
		}
		in.CoefUsing[i-1], err = getFloat("coef_using" + strconv.Itoa(i))
		if err != nil {
			return in, err
		}
	}
	for i := 1; i <= 9; i++ {
		in.ReactivePowerCoef[i-1], err = getFloat("reactive_power_coef" + strconv.Itoa(i))
		if err != nil {
			return in, err
		}
	}

	return in, nil
}

func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSONErrors(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"errors": msg})
}
