package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("error case", func(t *testing.T) {
		size := 0
		data, err := generateRandomElements(size)

		assert.Error(t, err)
		assert.Nil(t, data)

	})

	t.Run("success case", func(t *testing.T) {
		size := 10
		data, err := generateRandomElements(size)

		assert.NoError(t, err)
		assert.NotNil(t, data)
		assert.Len(t, data, size)

		for _, num := range data {
			assert.True(t, num >= 0 && num < size)
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("error case", func(t *testing.T) {
		data := []int{}
		max, err := maximum(data)

		assert.Error(t, err)
		assert.Equal(t, max, 0)

	})

	testCases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "large numders",
			input:    []int{99_999_999, 50_000_000, 10_000_000, 99_999_999},
			expected: 99_999_999,
		},
		{
			name:     "with zeros",
			input:    []int{0, 0, 25_000_000, 0, 10_000_000},
			expected: 25_000_000,
		},
		{
			name:     "small numbers",
			input:    []int{1, 2, 5, 4, 3},
			expected: 5,
		},
		{
			name:     "all zeros",
			input:    []int{0, 0, 0, 0, 0},
			expected: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			max, err := maximum(tc.input)

			require.NoError(t, err)
			assert.Equal(t, max, tc.expected)

		})
	}
}

func TestMaxChunks(t *testing.T) {
	t.Run("error case", func(t *testing.T) {
		data := []int{}
		max, err := maximum(data)

		assert.Error(t, err)
		assert.Equal(t, max, 0)

	})

	testCases := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "large numders",
			input:    []int{99_999_999, 50_000_000, 10_000_000, 99_999_999},
			expected: 99_999_999,
		},
		{
			name:     "with zeros",
			input:    []int{0, 0, 25_000_000, 0, 10_000_000},
			expected: 25_000_000,
		},
		{
			name:     "small numbers",
			input:    []int{1, 2, 5, 4, 3},
			expected: 5,
		},
		{
			name:     "all zeros",
			input:    []int{0, 0, 0, 0, 0},
			expected: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			max, err := maxChunks(tc.input)

			require.NoError(t, err)
			assert.Equal(t, max, tc.expected)

		})
	}

}
