package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	table := []struct {
		name     string
		size     int
		expected []int
	}{
		{
			name:     "negative size",
			size:     -5,
			expected: nil,
		},
		{
			name:     "zero size",
			size:     0,
			expected: nil,
		},
		{
			name:     "small size",
			size:     1,
			expected: make([]int, 1),
		},
		{
			name:     "normal size",
			size:     10,
			expected: make([]int, 10),
		},
	}

	for _, test := range table {
		t.Run(test.name, func(t *testing.T) {
			result := generateRandomElements(test.size)

			if test.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, len(test.expected), len(result))
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	table := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "empty slice",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "single element",
			input:    []int{10},
			expected: 10,
		},
		{
			name:     "max at start",
			input:    []int{10, 1, 5},
			expected: 10,
		},
		{
			name:     "max at end",
			input:    []int{1, 5, 10},
			expected: 10,
		},
		{
			name:     "max in middle",
			input:    []int{1, 10, 5},
			expected: 10,
		},
		{
			name:     "mixed numbers",
			input:    []int{-10, 0, 5},
			expected: 5,
		},
	}

	for _, test := range table {
		t.Run(test.name, func(t *testing.T) {
			result := maximum(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}
