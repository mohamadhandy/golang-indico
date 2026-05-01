package settlement_service

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"golang-indico/internal/entity/domain"
)

const csvDir = "/tmp/settlements"

func writeCSV(jobID string, settlements []domain.Settlement) (string, error) {
	if err := os.MkdirAll(csvDir, 0755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", csvDir, err)
	}

	path := filepath.Join(csvDir, jobID+".csv")
	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create csv: %w", err)
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	if err := w.Write([]string{"merchant_id", "date", "gross", "fee", "net", "txn_count"}); err != nil {
		return "", err
	}

	for _, s := range settlements {
		if err := w.Write([]string{
			s.MerchantID,
			s.Date.Format("2006-01-02"),
			strconv.FormatInt(s.GrossCents, 10),
			strconv.FormatInt(s.FeeCents, 10),
			strconv.FormatInt(s.NetCents, 10),
			strconv.FormatInt(s.TxnCount, 10),
		}); err != nil {
			return "", err
		}
	}

	return path, nil
}
