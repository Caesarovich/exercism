package clock

import "fmt"

type Clock struct {
	h int;
	m int;
}

func wrapAround(x, max int) int {
	return (x % max + max) % max
}

func New(h, m int) Clock {
	hours := h + (m - m % 60) / 60
	
	if m < 0 && m % 60 != 0 {
		hours -= 1
	}
	
	return Clock {
		h: wrapAround(hours, 24),
		m: wrapAround(m, 60),
	}
}

func (c Clock) Add(m int) Clock {
	return New(c.h, c.m + m)
}

func (c Clock) Subtract(m int) Clock {
	return New(c.h, c.m - m)
}

func (c Clock) String() string {
	return fmt.Sprintf("%02d:%02d", c.h, c.m)
}
