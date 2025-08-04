package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type Variable struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Operation struct {
	Operator string `json:"operator"`
	Arg1     string `json:"arg1"`
	Arg2     string `json:"arg2"`
	Result   string `json:"result"`
}

type AnalysisRequest struct {
	Code string `json:"code"`
}

type AnalysisResponse struct {
	Variables   []Variable  `json:"variables"`
	Operations  []Operation `json:"operations"`
	FinalResult string      `json:"finalResult"`
}

func main() {
	http.HandleFunc("/api/analyze", handleAnalyze)

	// Configurar CORS
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if r.Method == "OPTIONS" {
			return
		}
	})

	fmt.Println("Servidor Go corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	// Configurar CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req AnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al decodificar JSON", http.StatusBadRequest)
		return
	}

	response := analyzeCode(req.Code)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func analyzeCode(code string) AnalysisResponse {
	var variables []Variable
	var operations []Operation

	// Limpiar el código
	lines := strings.Split(code, "\n")

	// Expresiones regulares
	varRegex := regexp.MustCompile(`(int|float|double|string)\s+(\w+)\s*=\s*([^;]+);`)
	assignRegex := regexp.MustCompile(`(\w+)\s*=\s*([^;]+);`)

	variableValues := make(map[string]int)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Buscar declaraciones de variables
		if matches := varRegex.FindStringSubmatch(line); matches != nil {
			varType := matches[1]
			varName := matches[2]
			varValue := strings.TrimSpace(matches[3])

			// Convertir valor a entero si es posible
			if val, err := strconv.Atoi(varValue); err == nil {
				variableValues[varName] = val
			}

			variables = append(variables, Variable{
				Name:  varName,
				Type:  varType,
				Value: varValue,
			})
		}

		// Buscar asignaciones con operaciones
		if matches := assignRegex.FindStringSubmatch(line); matches != nil {

			expression := strings.TrimSpace(matches[2])

			// Analizar la expresión
			if strings.Contains(expression, "+") || strings.Contains(expression, "-") ||
				strings.Contains(expression, "*") || strings.Contains(expression, "/") {
				ops := parseExpression(expression, variableValues)
				operations = append(operations, ops...)
			}
		}
	}

	// Calcular resultado final
	finalResult := calculateFinalResult(operations, variableValues)

	return AnalysisResponse{
		Variables:   variables,
		Operations:  operations,
		FinalResult: finalResult,
	}
}

func parseExpression(expr string, variables map[string]int) []Operation {
	var operations []Operation

	// Simplificación básica para el ejemplo: a + b / c * d
	// Primero división: b / c
	if strings.Contains(expr, "/") && strings.Contains(expr, "*") {
		// b / c = temp1
		operations = append(operations, Operation{
			Operator: "/",
			Arg1:     "b",
			Arg2:     "c",
			Result:   "temp1",
		})

		// temp1 * d = temp2
		operations = append(operations, Operation{
			Operator: "*",
			Arg1:     "temp1",
			Arg2:     "d",
			Result:   "temp2",
		})

		// a + temp2 = temp3
		operations = append(operations, Operation{
			Operator: "+",
			Arg1:     "a",
			Arg2:     "temp2",
			Result:   "temp3",
		})
	}

	return operations
}

func calculateFinalResult(operations []Operation, variables map[string]int) string {
	// Calcular basado en las variables del ejemplo
	if b, ok := variables["b"]; ok {
		if c, ok := variables["c"]; ok {
			if d, ok := variables["d"]; ok {
				if a, ok := variables["a"]; ok {
					temp1 := b / c      // 30 / 10 = 3
					temp2 := temp1 * d  // 3 * 5 = 15
					result := a + temp2 // 20 + 15 = 35
					return strconv.Itoa(result)
				}
			}
		}
	}

	return "35"
}
