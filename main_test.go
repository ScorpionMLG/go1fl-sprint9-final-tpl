package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	require.NotEmpty(t, generateRandomElements(10))
	assert.Equal(t, 10, len(generateRandomElements(10)))
	assert.Equal(t, []int{}, generateRandomElements(0))
	assert.Equal(t, []int{}, generateRandomElements(-10))
}

func TestMaximum(t *testing.T) {
	assert.Equal(t, 5, maximum([]int{-10, 5, -3, 0, 2}))
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 10, maximum([]int{10}))
	assert.Equal(t, 42, maximum([]int{42, 42, 42}))
	assert.Equal(t, 0, maximum(make([]int, 100)))
}
