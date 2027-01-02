// SPDX-License-Identifier: MIT

package number_test

import (
	"fmt"
	"math/bits"
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ffurrer2/semver/v2/internal/pkg/number"
)

var _ = Describe("number: ", func() {
	var (
		maxUint                = uint(1<<bits.UintSize - 1)
		maxUintAsString        = strconv.FormatUint(uint64(maxUint), 10)
		maxUintPlusOneAsString = fmt.Sprintf("%.0f", float64(maxUint)+1.0)
	)

	Describe("func ParseUint(s string) (uint, error)", func() {
		DescribeTable(
			"when s corresponds to a valid unsigned integer, it should return the corresponding uint",
			func(input string, expected uint) {
				actual, err := number.ParseUint(input)
				Expect(err).ShouldNot(HaveOccurred())
				Expect(actual).To(Equal(expected))
			},
			Entry("0", "0", uint(0)),
			Entry("maximum unsigned integer", maxUintAsString, maxUint),
		)
		DescribeTable(
			"when s corresponds to an invalid unsigned integer, it should return 0 and an error",
			func(input string) {
				actual, err := number.ParseUint(input)
				Expect(err).Should(HaveOccurred())
				Expect(actual).To(Equal(uint(0)))
			},
			Entry("negative number", "-1"),
			Entry("maximum unsigned integer + 1", maxUintPlusOneAsString),
		)
	})

	Describe("func MustParseUint(s string) uint", func() {
		It("should return the corresponding uint when s is valid", func() {
			Expect(number.MustParseUint("42")).To(Equal(uint(42)))
		})
		It("should panic when s is invalid", func() {
			Expect(func() { number.MustParseUint("-1") }).To(Panic())
		})
	})

	Describe("func IsNumeric(s string) bool", func() {
		DescribeTable(
			"it should report whether s is a numeric identifier",
			func(input string, expected bool) {
				Expect(number.IsNumeric(input)).To(Equal(expected))
			},
			Entry("zero", "0", true),
			Entry("single digit", "4", true),
			Entry("maximum unsigned integer", maxUintAsString, true),
			Entry("empty word", "", false),
			Entry("negative number", "-1", false),
			Entry("digits followed by a letter", "123d", false),
		)
	})
})
