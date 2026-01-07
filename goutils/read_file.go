package utils

import (
	"encoding/csv"
	"fmt"
	"os"
)

func ReadCSVAsInterface(filePath string) ([]map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open csv file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}

	if len(records) < 1 {
		return nil, fmt.Errorf("csv file is empty")
	}

	headers := records[0]
	var result []map[string]interface{}

	for i := 1; i < len(records); i++ {
		row := records[i]
		record := make(map[string]interface{})

		for colIdx, header := range headers {
			if colIdx < len(row) {
				record[header] = row[colIdx]
			} else {
				record[header] = nil
			}
		}

		result = append(result, record)
	}

	return result, nil
}
