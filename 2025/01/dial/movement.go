package dial

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	Left  Direction = "L"
	Right Direction = "R"
)

type Direction string

type MovementSet struct {
	movements []Movement
}

func (s MovementSet) Apply(d Dial) (Dial, error) {
	var err error
	for _, movement := range s.movements {
		d, err = movement.Apply(d)
		if err != nil {
			break
		}
	}

	return d, err
}

func ReadMovements(r io.Reader) (MovementSet, error) {
	set := MovementSet{
		movements: make([]Movement, 0),
	}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		m, err := ParseMovement(scanner.Text())
		if err != nil {
			return MovementSet{}, fmt.Errorf("could not parse movement: %w", err)
		}
		set.movements = append(set.movements, m)
	}

	return set, nil
}

type Movement struct {
	direction Direction
	ticks     int
}

func (m Movement) Apply(d Dial) (Dial, error) {
	switch m.direction {
	case Left:
		return d.moveLeft(m.ticks), nil
	case Right:
		return d.moveRight(m.ticks), nil
	default:
		return Dial{}, fmt.Errorf("unknown direction: %s", m.direction)
	}
}

func ParseMovement(s string) (Movement, error) {
	m := Movement{}

	direction := strings.ToUpper(s[:1])
	switch direction {
	case "L":
		m.direction = Left
	case "R":
		m.direction = Right
	default:
		return Movement{}, fmt.Errorf("unknown direction: %s", direction)
	}

	positions, err := strconv.Atoi(s[1:])
	if err != nil {
		return Movement{}, fmt.Errorf("could not convert number of ticks: %w", err)
	}

	m.ticks = positions

	return m, nil
}
