package exercises

// Scale erwartet eine Liste von Zahlen und einen Faktor und liefert
// eine neue Liste, in der jede Zahl mit dem Faktor multipliziert ist.
//
// TODO
func Scale(numbers []int, factor int) []int {
	var zahlen []int
	for _, el := range numbers {
		zahlen = append(zahlen, el*factor)
	}
	return zahlen
}

// AllDigits erwartet eine Liste von Zahlen und liefert `true`,
// falls jede Zahl eine Ziffer von `0` bis `9` ist.
//
// TODO
func AllDigits(numbers []int) bool {
	for _, el := range numbers {
		if el > 9 || el < 0 {
			return false
		}
	}
	return true

}

// MissingToMultiple erwartet zwei Zahlen `n >= 0` und `m > 0` und liefert,
// was zu `n` mindestens addiert werden muss, damit die Summe durch `m`
// teilbar ist. Für `n = 89` und `m = 10` ist das Ergebnis also `1`,
// für `n = 100` und `m = 10` ist es `0`.
//
// TODO
func MissingToMultiple(n int, m int) int {
	if n%m == 0 {
		return 0
	}
	ergebnis := m - (n % m)
	return ergebnis
}
