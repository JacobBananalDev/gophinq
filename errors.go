package gophinq

import "errors"

// ErrNoElements is returned when a query contains no elements.
var ErrNoElements = errors.New("gophinq: no elements")

// ErrMultipleElements is returned when a query contains more than one element.
var ErrMultipleElements = errors.New("gophinq: multiple elements")
