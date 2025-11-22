package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {

	t.Run("with zero", func(t *testing.T) {
		size := 0
		data := generateRandomElements(size)

		assert.Nil(t, data)

	})

	t.Run("with a negative number", func(t *testing.T) {
		size := -1
		data := generateRandomElements(size)

		assert.Nil(t, data)
	})

	t.Run("with a positive number", func(t *testing.T) {
		size := 10
		data := generateRandomElements(size)

		assert.NotNil(t, data)
		assert.Len(t, data, size)

		for _, num := range data {
			assert.True(t, num >= 0)
		}
	})
}

func TestMaximum(t *testing.T) {

	testCases := []struct {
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
			name:     "large numders",
			input:    []int{10_000_000, 50_000_000, 99_999_999, 10_000_000},
			expected: 99_999_999,
		},
		{
			name:     "small numbers",
			input:    []int{1, 2, 5, 4, 3},
			expected: 5,
		},
		{
			name:     "max at start",
			input:    []int{10, 2, 2, 4, 5},
			expected: 10,
		},
		{
			name:     "max at end",
			input:    []int{4, 2, 2, 3, 10},
			expected: 10,
		},
		{
			name:     "with zeros",
			input:    []int{0, 0, 25_000_000, 0, 10_000_000},
			expected: 25_000_000,
		},
		{
			name:     "all zeros",
			input:    []int{0, 0, 0, 0, 0},
			expected: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			max := maximum(tc.input)

			assert.Equal(t, max, tc.expected)

		})
	}
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		data := []int{}
		max := maxChunks(data)

		assert.Equal(t, max, 0)
	})

}
