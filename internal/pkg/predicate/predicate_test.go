// SPDX-License-Identifier: MIT

package predicate_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ffurrer2/semver/v2/internal/pkg/predicate"
)

var _ = Describe("predicate: ", func() {
	constant := func(result bool) func(any) bool {
		return func(any) bool { return result }
	}

	DescribeTable(
		"func And[T any](p ...func(t T) bool) func(t T) bool",
		func(p0, p1, expected bool) {
			actual := predicate.And(constant(p0), constant(p1))(nil)
			Expect(actual).To(Equal(expected))
		},
		Entry("true && true == true", true, true, true),
		Entry("true && false == false", true, false, false),
		Entry("false && true == false", false, true, false),
		Entry("false && false == false", false, false, false),
	)

	DescribeTable(
		"func Negate[T any](p func(t T) bool) func(t T) bool",
		func(p, expected bool) {
			actual := predicate.Negate(constant(p))(nil)
			Expect(actual).To(Equal(expected))
		},
		Entry("!true == false", true, false),
		Entry("!false == true", false, true),
	)

	DescribeTable(
		"func Or[T any](p ...func(t T) bool) func(t T) bool",
		func(p0, p1, expected bool) {
			actual := predicate.Or(constant(p0), constant(p1))(nil)
			Expect(actual).To(Equal(expected))
		},
		Entry("true || true == true", true, true, true),
		Entry("true || false == true", true, false, true),
		Entry("false || true == true", false, true, true),
		Entry("false || false == false", false, false, false),
	)
})
