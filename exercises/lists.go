package exercises

import "errors"

// Sum erwartet eine Liste von Zahlen und liefert ihre Summe.
// Die Summe der leeren Liste ist `0`.
//
// TODO
func Sum(numbers []int) int {
	ergebnis := 0
	for _, el := range numbers {
		ergebnis += el
	}
	return ergebnis
}

// Product erwartet zwei gleich lange Listen von Zahlen und liefert
// eine neue Liste mit den Produkten der Elemente an derselben Stelle.
// Für `[1, 2, 3]` und `[4, 5, 6]` ist das Ergebnis also `[4, 10, 18]`.
//
// TODO
func Product(a []int, b []int) []int {
	var ergebnis []int
	//ergebnis := []int{}
	if len(a) == len(b) {
		for i, el1 := range a {
			ergebnis = append(ergebnis, el1*b[i])
		}
	}
	return ergebnis
}

// Repeat erwartet eine nicht leere Liste `pattern` und eine Länge und
// liefert eine Liste dieser Länge, in der sich `pattern` wiederholt.
// Für `[1, 3]` und die Länge `5` ist das Ergebnis also `[1, 3, 1, 3, 1]`.
//
// TODO
func Repeat(pattern []int, length int) []int {
	var ergebnis []int
	anzahl := length / len(pattern)
	extra := length % len(pattern)
	for i := 0; i < anzahl; i++ {
		ergebnis = append(ergebnis, pattern...)
	}
	for i := 0; i < extra; i++ {
		ergebnis = append(ergebnis, pattern[i])
	}
	return ergebnis
}

// WeightedSum erwartet eine Liste von Zahlen und eine gleich lange
// Liste von Gewichten. Sie liefert die Summe der Zahlen, jeweils
// multipliziert mit dem Gewicht an derselben Stelle.
// Für `[4, 0, 6]` und `[1, 3, 1]` ist das Ergebnis also
// `4*1 + 0*3 + 6*1 = 10`.
//
// TODO
func WeightedSum(numbers []int, weights []int) (int, error) {
	ergebnis := 0
	if len(numbers) != len(weights) {
		return 0, errors.New("Listen nicht gleichlang")
	}
	for i, el := range numbers {
		ergebnis += el * weights[i]
	}
	return ergebnis, nil
}
