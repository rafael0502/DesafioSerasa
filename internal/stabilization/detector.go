package stabilization

import (
	"math"
	"sync"
	"time"
)

type Detector struct {
	mu      sync.Mutex
	buffers map[string]*buffer
}

type buffer struct {
	values     []float64
	lastStable float64
	stableAt   time.Time
}

const (
	stableWindowSize  = 5
	stableThresholdKg = 2.0
	stableRepeatDelta = 0.5
)

func NewDetector() *Detector {
	return &Detector{
		buffers: make(map[string]*buffer),
	}
}

func (d *Detector) AddSample(scaleID string, plate string, weight float64) (bool, float64) {
	d.mu.Lock()
	defer d.mu.Unlock()

	key := scaleID + "|" + plate
	buf, ok := d.buffers[key]
	if !ok {
		buf = &buffer{}
		d.buffers[key] = buf
	}

	buf.values = append(buf.values, weight)
	if len(buf.values) > stableWindowSize*2 {
		buf.values = buf.values[len(buf.values)-(stableWindowSize*2):]
	}

	if len(buf.values) < stableWindowSize {
		return false, 0
	}

	min := buf.values[0]
	max := buf.values[0]
	sum := 0.0
	for _, v := range buf.values[len(buf.values)-stableWindowSize:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
		sum += v
	}

	if max-min > stableThresholdKg {
		return false, 0
	}

	average := sum / float64(stableWindowSize)
	if buf.lastStable > 0 && math.Abs(average-buf.lastStable) < stableRepeatDelta {
		return false, 0
	}

	buf.lastStable = average
	buf.stableAt = time.Now()
	return true, average
}
