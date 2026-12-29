package domain

import "time"

// ReportTimeZone decides where one business day ends and the next begins.
const ReportTimeZone = "Asia/Jakarta"

// DailySales totals the orders created on one day in ReportTimeZone. Cancelled
// orders are left out.
type DailySales struct {
	Date       string `json:"date"`
	OrderCount int64  `json:"order_count"`
	ItemsSold  int64  `json:"items_sold"`
	TotalSales int64  `json:"total_sales"`
}

// ValidateReportDate accepts YYYY-MM-DD, or nothing for today.
func ValidateReportDate(date string) error {
	if date == "" {
		return nil
	}
	if t, err := time.Parse(time.DateOnly, date); err != nil || t.Year() < 1 {
		return Invalid("date", "must be a valid date in the form YYYY-MM-DD")
	}
	return nil
}
