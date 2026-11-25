package stat_aggregate

import (
	"math"

	"github.com/goccy/googlesqlite/internal/value"
)

// moments keeps the means, the variances and the covariance of pairs of
// numbers. The order of its operations is BigQuery's, so that the last digits
// are too.
type moments struct {
	count                float64
	meanX, meanY         float64
	varianceX, varianceY float64
	covariance           float64
}

func (m *moments) add(x, y float64) {
	m.count++
	weight := 1 / m.count
	dx, dy := x-m.meanX, y-m.meanY
	m.varianceX += (dx*(dx*(1-weight)) - m.varianceX) * weight
	m.varianceY += (dy*(dy*(1-weight)) - m.varianceY) * weight
	m.covariance += ((dx*(1-weight))*dy - m.covariance) * weight
	m.meanX += dx * weight
	m.meanY += dy * weight
}

// addValues adds a pair unless one of the values is NULL.
func (m *moments) addValues(x, y value.Value) error {
	if x == nil || y == nil {
		return nil
	}
	fx, err := x.ToFloat64()
	if err != nil {
		return err
	}
	fy, err := y.ToFloat64()
	if err != nil {
		return err
	}
	m.add(fx, fy)
	return nil
}

func (m *moments) correlation() float64 {
	return m.covariance / math.Sqrt(m.varianceX*m.varianceY)
}

// population returns a moment, or NULL without a value.
func (m *moments) population(moment float64) value.Value {
	if m.count < 1 {
		return nil
	}
	return value.FloatValue(moment)
}

// sample returns the estimate that a sample gives for a moment, or NULL for
// fewer than two values.
func (m *moments) sample(moment float64) value.Value {
	if m.count < 2 {
		return nil
	}
	return value.FloatValue(moment * m.count / (m.count - 1))
}
