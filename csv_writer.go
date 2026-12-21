package main

import (
	"encoding/csv"
	"os"
)

func main() {
	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"Udin", "Jaelani", "Kurniawan"})
	_ = writer.Write([]string{"Luna", "Kiro", "Jugo"})
	_ = writer.Write([]string{"Susan", "Rune", "Jeager"})

	writer.Flush()
}
