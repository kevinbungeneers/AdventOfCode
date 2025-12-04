package dial

const Size = 100

type Dial struct {
	position           int
	timesPointedAtZero int
	timesPassedZero    int
}

func (d Dial) Position() int {
	return d.position
}

func (d Dial) TimesPointedAtZero() int {
	return d.timesPointedAtZero
}

func (d Dial) TimesPassedZero() int {
	return d.timesPassedZero
}

func (d Dial) moveLeft(ticks int) Dial {
	// Determine the distance to zero. This is effectively the position we're at, since we're moving left.
	// If we're at zero, wrap around to 100.
	distToZero := d.position
	if distToZero == 0 {
		distToZero = Size
	}

	// If the number of ticks is greater than or equal to the distance to zero, we've hit zero at least once.
	// Calculate the total number of times we've hit zero and add it to the passed zero counter.
	// If we end up exactly on zero, subtract one from the total hits to prevent counting it twice.
	if ticks >= distToZero {
		totalHits := 1 + (ticks-distToZero)/Size

		if (ticks-distToZero)%Size == 0 {
			d.timesPointedAtZero++
			d.timesPassedZero += totalHits - 1
		} else {
			d.timesPassedZero += totalHits
		}
	}

	// Calculate the new position.
	d.position = (d.position - ticks) % Size
	if d.position < 0 {
		d.position += Size
	}

	return d
}

func (d Dial) moveRight(ticks int) Dial {
	// Determine the distance to zero. Since we're moving right and the maximum is 100,
	// the distance is always our position substracted from 100.
	distToZero := Size - d.position

	// If the number of ticks is greater than or equal to the distance to zero, we've hit zero at least once.
	// Calculate the total number of times we've hit zero and add it to the passed zero counter.
	// If we end up exactly on zero, subtract one from the total hits to prevent counting it twice.
	if ticks >= distToZero {
		totalHits := 1 + (ticks-distToZero)/Size

		// Check if we landed exactly on zero at the end
		if (ticks-distToZero)%Size == 0 {
			d.timesPointedAtZero++
			d.timesPassedZero += totalHits - 1
		} else {
			d.timesPassedZero += totalHits
		}
	}

	// Calculate the new position.
	d.position = (d.position + ticks) % Size

	return d
}

func New(pos int) Dial {
	return Dial{position: pos}
}
