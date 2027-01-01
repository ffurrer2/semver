// SPDX-License-Identifier: MIT

package semver_test

import (
	"sort"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ffurrer2/semver/v2/pkg/semver"
)

var _ = Describe("semver:", func() {
	Describe("type InvalidSemVerError string", func() {
		Context("when error message is set", func() {
			It("should return the correct error message", func() {
				err := semver.InvalidSemVerError("0")
				Expect(err.Error()).To(Equal("invalid semantic version: 0"))
			})
		})
	})

	Describe("type SemVer struct", func() {
		It("should implement the sort.Interface interface", func() {
			actual := []semver.SemVer{
				{Major: 1, Minor: 0, Patch: 0, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 1, Patch: 1, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 0, Patch: 1, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 0, Patch: 0, PreRelease: []string{}, BuildMetadata: []string{}},
			}
			sort.Sort(semver.BySemVer(actual))

			expected := []semver.SemVer{
				{Major: 1, Minor: 0, Patch: 0, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 0, Patch: 0, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 0, Patch: 1, PreRelease: []string{}, BuildMetadata: []string{}},
				{Major: 1, Minor: 1, Patch: 1, PreRelease: []string{}, BuildMetadata: []string{}},
			}
			Expect(actual).To(Equal(expected))
		})

		It("should sort the precedence example of the specification", func() {
			expected := []string{
				"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0",
			}

			versions := make([]semver.SemVer, 0, len(expected))
			for _, i := range []int{5, 7, 0, 3, 6, 2, 4, 1} {
				versions = append(versions, *semver.MustParse(expected[i]))
			}

			sort.Sort(semver.BySemVer(versions))

			actual := make([]string, 0, len(versions))
			for _, version := range versions {
				actual = append(actual, version.String())
			}

			Expect(actual).To(Equal(expected))
		})
	})

	Describe("func Parse(s string) (*SemVer, error)", func() {
		Describe("when input is a valid semantic version", func() {
			DescribeTable(
				"it should not error and return the correct SemVer struct",
				func(input string, major, minor, patch int, preRelease, buildMetadata string) {
					actual, err := semver.Parse(input)
					expected := semver.SemVer{
						Major:         uint(major),
						Minor:         uint(minor),
						Patch:         uint(patch),
						PreRelease:    splitDotSeparatedString(preRelease),
						BuildMetadata: splitDotSeparatedString(buildMetadata),
					}

					Expect(err).ShouldNot(HaveOccurred())
					Expect(actual).To(Equal(&expected))
				},
				Entry("0.0.0", "0.0.0", 0, 0, 0, "", ""),
				Entry("0.0.1", "0.0.1", 0, 0, 1, "", ""),
				Entry("0.1.0", "0.1.0", 0, 1, 0, "", ""),
				Entry("1.0.0", "1.0.0", 1, 0, 0, "", ""),
				Entry("10.10.10", "10.10.10", 10, 10, 10, "", ""),
				Entry("1.0.0-0.3.7", "1.0.0-0.3.7", 1, 0, 0, "0.3.7", ""),
				Entry("1.0.0-0alpha1", "1.0.0-0alpha1", 1, 0, 0, "0alpha1", ""),
				Entry("1.0.0-alpha.beta", "1.0.0-alpha.beta", 1, 0, 0, "alpha.beta", ""),
				Entry("1.0.0-alpha", "1.0.0-alpha", 1, 0, 0, "alpha", ""),
				Entry("1.0.0-alpha+001", "1.0.0-alpha+001", 1, 0, 0, "alpha", "001"),
				Entry("1.0.0-beta+exp.sha.5114f85", "1.0.0-beta+exp.sha.5114f85", 1, 0, 0, "beta", "exp.sha.5114f85"),
				Entry("1.0.0-x.7.z.92", "1.0.0-x.7.z.92", 1, 0, 0, "x.7.z.92", ""),
				Entry("1.0.0+20130313144700", "1.0.0+20130313144700", 1, 0, 0, "", "20130313144700"),
				Entry("1.2.3", "1.2.3", 1, 2, 3, "", ""),
				Entry("1.0.0-0", "1.0.0-0", 1, 0, 0, "0", ""),
				Entry("1.0.0-x-y-z.--", "1.0.0-x-y-z.--", 1, 0, 0, "x-y-z.--", ""),
				Entry("1.0.0--1", "1.0.0--1", 1, 0, 0, "-1", ""),
				Entry("1.0.0-01a", "1.0.0-01a", 1, 0, 0, "01a", ""),
				Entry("1.0.0-RC.1", "1.0.0-RC.1", 1, 0, 0, "RC.1", ""),
				Entry("1.0.0+21AF26D3----117B344092BD", "1.0.0+21AF26D3----117B344092BD", 1, 0, 0, "", "21AF26D3----117B344092BD"),
				Entry("1.0.0+build-1", "1.0.0+build-1", 1, 0, 0, "", "build-1"),
				Entry("1.0.0+00.01", "1.0.0+00.01", 1, 0, 0, "", "00.01"),
			)
		})

		Describe("when input is not a valid semantic version", func() {
			DescribeTable(
				"it should error",
				func(input string) {
					actual, err := semver.Parse(input)
					Expect(err).To(HaveOccurred())
					Expect(actual).To(BeNil())
				},
				Entry("empty word", ""),
				Entry("abc", "abc"),
				Entry("0", "0"),
				Entry("0.0", "0.0"),
				Entry("0.0.", "0.0."),
				Entry(".0.0", ".0.0"),
				Entry("0.0.a", "0.0.a"),
				Entry("00.0.0", "00.0.0"),
				Entry("0.00.0", "0.00.0"),
				Entry("0.0.00", "0.0.00"),
				Entry("0.0.0-", "0.0.0-"),
				Entry("0.0.0-alpha+", "0.0.0-alpha+"),
				Entry("v prefix", "v1.2.3"),
				Entry("negative major", "-1.0.0"),
				Entry("negative minor", "1.-1.0"),
				Entry("four core numbers", "1.2.3.4"),
				Entry("empty major", ".1.0"),
				Entry("empty minor", "1..0"),
				Entry("leading space", " 1.0.0"),
				Entry("trailing space", "1.0.0 "),
				Entry("trailing newline", "1.0.0\n"),
				Entry("two lines", "1.0.0\n2.0.0"),
				Entry("empty build metadata", "1.0.0+"),
				Entry("empty first pre-release identifier", "1.0.0-.a"),
				Entry("empty middle pre-release identifier", "1.0.0-a..b"),
				Entry("empty last pre-release identifier", "1.0.0-a."),
				Entry("leading zero in numeric pre-release identifier", "1.0.0-01"),
				Entry("leading zero in later numeric pre-release identifier", "1.0.0-alpha.01"),
				Entry("empty pre-release before build metadata", "1.0.0-+001"),
				Entry("empty first build identifier", "1.0.0+.a"),
				Entry("empty middle build identifier", "1.0.0+a..b"),
				Entry("empty last build identifier", "1.0.0+a."),
				Entry("two plus signs", "1.0.0+a+b"),
				Entry("underscore in pre-release", "1.0.0-al_pha"),
				Entry("underscore in build metadata", "1.0.0+bu_ild"),
				Entry("non-ASCII letter in pre-release", "1.0.0-älpha"),
				Entry("non-ASCII letter in build metadata", "1.0.0+büild"),
				Entry("non-ASCII digit", "1.0.٣"),
			)
		})
	})

	Describe("func MustParse(s string) *SemVer", func() {
		Describe("when input is a valid semantic version", func() {
			DescribeTable(
				"it should not panic and return the correct SemVer struct",
				func(input string, major, minor, patch int, preRelease, buildMetadata string) {
					actual := semver.MustParse(input)
					expected := semver.SemVer{
						Major:         uint(major),
						Minor:         uint(minor),
						Patch:         uint(patch),
						PreRelease:    splitDotSeparatedString(preRelease),
						BuildMetadata: splitDotSeparatedString(buildMetadata),
					}
					Expect(actual).To(Equal(&expected))
				},
				Entry("1.0.0-alpha.1", "1.0.0-alpha.1", 1, 0, 0, "alpha.1", ""),
			)
		})

		Describe("when input is not a valid semantic version", func() {
			DescribeTable(
				"it should panic",
				func(input string) {
					Expect(func() { semver.MustParse(input) }).Should(Panic())
				},
				Entry("abc", "abc"),
			)
		})
	})

	Describe("func IsValid(s string) bool", func() {
		Describe("when input is a valid semantic version", func() {
			DescribeTable(
				"it should return true",
				func(input string) {
					actual := semver.IsValid(input)
					Expect(actual).To(BeTrue())
				},
				Entry("0.0.0", "0.0.0"),
				Entry("10.10.10", "10.10.10"),
				Entry("1.0.0-0alpha1", "1.0.0-0alpha1"),
				Entry("1.0.0-alpha+001", "1.0.0-alpha+001"),
				Entry("1.0.0-x.7.z.92", "1.0.0-x.7.z.92"),
				Entry("1.0.0+20130313144700", "1.0.0+20130313144700"),
				Entry("1.0.0-x-y-z.--", "1.0.0-x-y-z.--"),
				Entry("1.0.0+21AF26D3----117B344092BD", "1.0.0+21AF26D3----117B344092BD"),
			)
		})

		Describe("when input is not a valid semantic version", func() {
			DescribeTable(
				"it should return false",
				func(input string) {
					actual := semver.IsValid(input)
					Expect(actual).To(BeFalse())
				},
				Entry("empty word", ""),
				Entry("0.0", "0.0"),
				Entry("00.0.0", "00.0.0"),
				Entry("0.0.0-", "0.0.0-"),
				Entry("0.0.0-alpha+", "0.0.0-alpha+"),
				Entry("v prefix", "v1.2.3"),
				Entry("leading zero in numeric pre-release identifier", "1.0.0-01"),
			)
		})
	})

	Describe("func (s *SemVer) SetMajor(major uint)", func() {
		It("should set the major version correctly", func() {
			sut := semver.SemVer{
				Major:         0,
				Minor:         0,
				Patch:         0,
				PreRelease:    []string{},
				BuildMetadata: []string{},
			}
			sut.SetMajor(1)
			Expect(sut.Major).To(Equal(uint(1)))
			Expect(sut.Minor).To(Equal(uint(0)))
			Expect(sut.Patch).To(Equal(uint(0)))
			Expect(sut.PreRelease).To(Equal([]string{}))
			Expect(sut.BuildMetadata).To(Equal([]string{}))
		})
	})

	Describe("func (s *SemVer) SetMinor(minor uint)", func() {
		It("should set the minor version correctly", func() {
			sut := semver.SemVer{
				Major:         0,
				Minor:         0,
				Patch:         0,
				PreRelease:    []string{},
				BuildMetadata: []string{},
			}
			sut.SetMinor(1)
			Expect(sut.Major).To(Equal(uint(0)))
			Expect(sut.Minor).To(Equal(uint(1)))
			Expect(sut.Patch).To(Equal(uint(0)))
			Expect(sut.PreRelease).To(Equal([]string{}))
			Expect(sut.BuildMetadata).To(Equal([]string{}))
		})
	})

	Describe("func (s *SemVer) SetPatch(patch uint)", func() {
		It("should set the patch version correctly", func() {
			sut := semver.SemVer{
				Major:         0,
				Minor:         0,
				Patch:         0,
				PreRelease:    []string{},
				BuildMetadata: []string{},
			}
			sut.SetPatch(1)
			Expect(sut.Major).To(Equal(uint(0)))
			Expect(sut.Minor).To(Equal(uint(0)))
			Expect(sut.Patch).To(Equal(uint(1)))
			Expect(sut.PreRelease).To(Equal([]string{}))
			Expect(sut.BuildMetadata).To(Equal([]string{}))
		})
	})

	Describe("func (s *SemVer) SetPreRelease(preRelease []string)", func() {
		It("should set the preRelease identifiers correctly", func() {
			sut := semver.SemVer{
				Major:         0,
				Minor:         0,
				Patch:         0,
				PreRelease:    []string{},
				BuildMetadata: []string{},
			}
			sut.SetPreRelease([]string{"alpha", "1"})
			Expect(sut.Major).To(Equal(uint(0)))
			Expect(sut.Minor).To(Equal(uint(0)))
			Expect(sut.Patch).To(Equal(uint(0)))
			Expect(sut.PreRelease).To(Equal([]string{"alpha", "1"}))
			Expect(sut.BuildMetadata).To(Equal([]string{}))
		})
	})

	Describe("func (s *SemVer) SetBuildMetadata(buildMetadata []string)", func() {
		It("should set the buildMetadata identifiers correctly", func() {
			sut := semver.SemVer{
				Major:         0,
				Minor:         0,
				Patch:         0,
				PreRelease:    []string{},
				BuildMetadata: []string{},
			}
			sut.SetBuildMetadata([]string{"2020.01.01", "001"})
			Expect(sut.Major).To(Equal(uint(0)))
			Expect(sut.Minor).To(Equal(uint(0)))
			Expect(sut.Patch).To(Equal(uint(0)))
			Expect(sut.PreRelease).To(Equal([]string{}))
			Expect(sut.BuildMetadata).To(Equal([]string{"2020.01.01", "001"}))
		})
	})

	Describe("func (s SemVer) NextMajor() *SemVer", func() {
		DescribeTable(
			"it should return the next major semantic version",
			func(input, expected string) {
				sut, err := semver.Parse(input)
				Expect(err).ShouldNot(HaveOccurred())

				actual := sut.NextMajor().String()
				Expect(actual).To(Equal(expected))
			},
			Entry("0.0.0", "0.0.0", "1.0.0"),
			Entry("1.1.1", "1.1.1", "2.0.0"),
			Entry("10.10.10", "10.10.10", "11.0.0"),
			Entry("1.0.0-alpha", "1.0.0-alpha", "1.0.0"),
			Entry("1.0.0-alpha+001", "1.0.0-alpha+001", "1.0.0"),
			Entry("1.0.0+20130313144700", "1.0.0+20130313144700", "2.0.0"),
			Entry("1.2.3-alpha", "1.2.3-alpha", "1.2.3"),
		)

		Context("when s.Major is equal to MaxMajor", func() {
			It("should panic with ErrNextMajorUintOverflow", func() {
				version := semver.SemVer{
					Major:         semver.MaxMajor,
					Minor:         0,
					Patch:         0,
					PreRelease:    []string{},
					BuildMetadata: []string{},
				}
				sut := func() {
					version.NextMajor()
				}
				Expect(sut).To(PanicWith(MatchError(semver.ErrNextMajorUintOverflow)))
			})
		})
	})

	Describe("func (s SemVer) NextMinor() *SemVer", func() {
		DescribeTable(
			"it should return the next minor semantic version",
			func(input, expected string) {
				sut, err := semver.Parse(input)
				Expect(err).ShouldNot(HaveOccurred())

				actual := sut.NextMinor().String()
				Expect(actual).To(Equal(expected))
			},
			Entry("0.0.0", "0.0.0", "0.1.0"),
			Entry("1.1.1", "1.1.1", "1.2.0"),
			Entry("10.10.10", "10.10.10", "10.11.0"),
			Entry("1.0.0-alpha", "1.0.0-alpha", "1.0.0"),
			Entry("1.0.0-alpha+001", "1.0.0-alpha+001", "1.0.0"),
			Entry("1.0.0+20130313144700", "1.0.0+20130313144700", "1.1.0"),
			Entry("1.2.3-alpha", "1.2.3-alpha", "1.2.3"),
			Entry("1.9.0", "1.9.0", "1.10.0"),
		)

		Context("when s.Minor is equal to MaxMinor", func() {
			It("should panic with ErrNextMinorUintOverflow", func() {
				version := semver.SemVer{
					Major:         0,
					Minor:         semver.MaxMinor,
					Patch:         0,
					PreRelease:    []string{},
					BuildMetadata: []string{},
				}
				sut := func() {
					version.NextMinor()
				}
				Expect(sut).To(PanicWith(MatchError(semver.ErrNextMinorUintOverflow)))
			})
		})
	})

	Describe("func (s SemVer) NextPatch() *SemVer", func() {
		DescribeTable(
			"it should return the next patch semantic version",
			func(input, expected string) {
				sut, err := semver.Parse(input)
				Expect(err).ShouldNot(HaveOccurred())

				actual := sut.NextPatch().String()
				Expect(actual).To(Equal(expected))
			},
			Entry("0.0.0", "0.0.0", "0.0.1"),
			Entry("1.1.1", "1.1.1", "1.1.2"),
			Entry("10.10.10", "10.10.10", "10.10.11"),
			Entry("1.0.0-alpha", "1.0.0-alpha", "1.0.0"),
			Entry("1.0.0-alpha+001", "1.0.0-alpha+001", "1.0.0"),
			Entry("1.0.0+20130313144700", "1.0.0+20130313144700", "1.0.1"),
			Entry("1.2.3-alpha", "1.2.3-alpha", "1.2.3"),
		)

		Context("when s.Patch is equal to MaxPatch", func() {
			It("should panic with ErrNextPatchUintOverflow", func() {
				version := semver.SemVer{
					Major:         0,
					Minor:         0,
					Patch:         semver.MaxPatch,
					PreRelease:    []string{},
					BuildMetadata: []string{},
				}
				sut := func() {
					version.NextPatch()
				}
				Expect(sut).To(PanicWith(MatchError(semver.ErrNextPatchUintOverflow)))
			})
		})
	})

	Describe("func (s SemVer) IsValid() bool", func() {
		Describe("when s is a valid semantic version", func() {
			DescribeTable(
				"it should return true",
				func(input string) {
					sut, err := semver.Parse(input)
					Expect(err).ShouldNot(HaveOccurred())

					actual := sut.IsValid()
					Expect(actual).To(BeTrue())
				},
				Entry("0.0.0", "0.0.0"),
				Entry("10.10.10", "10.10.10"),
				Entry("1.0.0-alpha.beta", "1.0.0-alpha.beta"),
				Entry("1.0.0-beta+exp.sha.5114f85", "1.0.0-beta+exp.sha.5114f85"),
				Entry("1.0.0+20130313144700", "1.0.0+20130313144700"),
			)
		})

		Describe("when s is not a valid semantic version", func() {
			It("should return false", func() {
				sut := semver.SemVer{
					Major:         0,
					Minor:         0,
					Patch:         0,
					PreRelease:    []string{"00"},
					BuildMetadata: []string{},
				}
				actual := sut.IsValid()
				Expect(actual).To(BeFalse())
			})
		})
	})

	Describe("func (s *SemVer) IsRelease() bool", func() {
		Describe("when s is valid a release version", func() {
			DescribeTable(
				"should return true",
				func(input string) {
					sut, err := semver.Parse(input)
					Expect(err).ShouldNot(HaveOccurred())

					actual := sut.IsRelease()
					Expect(actual).To(BeTrue())
				},
				Entry("0.0.0", "0.0.0"),
				Entry("10.10.10", "10.10.10"),
			)
		})
		Describe("when s is valid not a release version", func() {
			DescribeTable(
				"should return true",
				func(input string) {
					sut, err := semver.Parse(input)
					Expect(err).ShouldNot(HaveOccurred())

					actual := sut.IsRelease()
					Expect(actual).To(BeFalse())
				},
				Entry("1.0.0-alpha", "1.0.0-alpha"),
				Entry("1.0.0-alpha+001", "1.0.0-alpha+001"),
				Entry("1.0.0+20130313144700", "1.0.0+20130313144700"),
			)
		})
	})

	Describe("func (s SemVer) CompareTo(o SemVer) int", func() {
		Describe("when s != o", func() {
			DescribeTable(
				"it should return -1",
				func(a, b string) {
					semverA, err := semver.Parse(a)
					Expect(err).ShouldNot(HaveOccurred())
					semverB, err := semver.Parse(b)
					Expect(err).ToNot(HaveOccurred())

					actual := semverA.CompareTo(*semverB)
					Expect(actual).To(Equal(-1))
				},
				Entry("1.0.0 != 2.0.0", "1.0.0", "2.0.0"),
				Entry("2.0.0 != 2.1.0", "2.0.0", "2.1.0"),
				Entry("2.1.0 != 2.1.1", "2.1.0", "2.1.1"),
				Entry("1.0.0-alpha != 1.0.0", "1.0.0-alpha", "1.0.0"),
				Entry("1.0.0-alpha != 1.0.0-alpha.1", "1.0.0-alpha", "1.0.0-alpha.1"),
				Entry("1.0.0-alpha.1 != 1.0.0-alpha.beta", "1.0.0-alpha.1", "1.0.0-alpha.beta"),
				Entry("1.0.0-alpha.beta != 1.0.0-beta", "1.0.0-alpha.beta", "1.0.0-beta"),
				Entry("1.0.0-beta != 1.0.0-beta.2", "1.0.0-beta", "1.0.0-beta.2"),
				Entry("1.0.0-beta.2 != 1.0.0-beta.11", "1.0.0-beta.2", "1.0.0-beta.11"),
				Entry("1.0.0-beta.11 != 1.0.0-rc.1", "1.0.0-beta.11", "1.0.0-rc.1"),
				Entry("1.0.0-rc.1 != 1.0.0", "1.0.0-rc.1", "1.0.0"),
				Entry("1.9.0 < 1.10.0", "1.9.0", "1.10.0"),
				Entry("1.0.9 < 1.0.10", "1.0.9", "1.0.10"),
				Entry("9.0.0 < 10.0.0", "9.0.0", "10.0.0"),
				Entry("1.9.9 < 2.0.0", "1.9.9", "2.0.0"),
				Entry("1.0.0 < 1.0.1-alpha", "1.0.0", "1.0.1-alpha"),
				Entry("1.0.0-9 < 1.0.0-10", "1.0.0-9", "1.0.0-10"),
				Entry("1.0.0-Beta < 1.0.0-alpha", "1.0.0-Beta", "1.0.0-alpha"),
				Entry("1.0.0-a-b < 1.0.0-a0", "1.0.0-a-b", "1.0.0-a0"),
				Entry("1.0.0-rc10 < 1.0.0-rc9", "1.0.0-rc10", "1.0.0-rc9"),
				Entry("1.0.0-alpha.2 < 1.0.0-beta.1", "1.0.0-alpha.2", "1.0.0-beta.1"),
				Entry("1.0.0-alpha.beta.1 < 1.0.0-beta", "1.0.0-alpha.beta.1", "1.0.0-beta"),
				Entry("1.0.0-alpha+2 < 1.0.0+1", "1.0.0-alpha+2", "1.0.0+1"),
				Entry("1.0.0-2 < 1.0.0-10a", "1.0.0-2", "1.0.0-10a"),
				Entry("1.0.0-1 < 1.0.0-0alpha1", "1.0.0-1", "1.0.0-0alpha1"),
				Entry("1.0.0-dev.6 < 1.0.0-dev.5114f85", "1.0.0-dev.6", "1.0.0-dev.5114f85"),
				Entry("1.0.0-1 < 1.0.0--", "1.0.0-1", "1.0.0--"),
				Entry("1.0.0-99999999999999999999 < 1.0.0-100000000000000000000", "1.0.0-99999999999999999999", "1.0.0-100000000000000000000"),
			)
		})

		Describe("when s > o", func() {
			DescribeTable(
				"it should return 1",
				func(a, b string) {
					semverA, err := semver.Parse(a)
					Expect(err).ShouldNot(HaveOccurred())
					semverB, err := semver.Parse(b)
					Expect(err).ToNot(HaveOccurred())

					actual := semverA.CompareTo(*semverB)
					Expect(actual).To(Equal(1))
				},
				Entry("2.0.0 > 1.0.0", "2.0.0", "1.0.0"),
				Entry("2.1.0 > 2.0.0", "2.1.0", "2.0.0"),
				Entry("2.1.1 > 2.1.0", "2.1.1", "2.1.0"),
				Entry("1.0.0 > 1.0.0-alpha", "1.0.0", "1.0.0-alpha"),
				Entry("1.0.0-alpha.1 > 1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha"),
				Entry("1.0.0-alpha.beta > 1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-alpha.1"),
				Entry("1.0.0-beta > 1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-alpha.beta"),
				Entry("1.0.0-beta.2 > 1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta"),
				Entry("1.0.0-beta.11 > 1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-beta.2"),
				Entry("1.0.0-rc.1 > 1.0.0-beta.11", "1.0.0-rc.1", "1.0.0-beta.11"),
				Entry("1.0.0 > 1.0.0-rc.1", "1.0.0", "1.0.0-rc.1"),
				Entry("1.10.0 > 1.9.0", "1.10.0", "1.9.0"),
				Entry("1.0.10 > 1.0.9", "1.0.10", "1.0.9"),
				Entry("10.0.0 > 9.0.0", "10.0.0", "9.0.0"),
				Entry("2.0.0 > 1.9.9", "2.0.0", "1.9.9"),
				Entry("1.0.1-alpha > 1.0.0", "1.0.1-alpha", "1.0.0"),
				Entry("1.0.0-10 > 1.0.0-9", "1.0.0-10", "1.0.0-9"),
				Entry("1.0.0-alpha > 1.0.0-Beta", "1.0.0-alpha", "1.0.0-Beta"),
				Entry("1.0.0-a0 > 1.0.0-a-b", "1.0.0-a0", "1.0.0-a-b"),
				Entry("1.0.0-rc9 > 1.0.0-rc10", "1.0.0-rc9", "1.0.0-rc10"),
				Entry("1.0.0-beta.1 > 1.0.0-alpha.2", "1.0.0-beta.1", "1.0.0-alpha.2"),
				Entry("1.0.0-beta > 1.0.0-alpha.beta.1", "1.0.0-beta", "1.0.0-alpha.beta.1"),
				Entry("1.0.0+1 > 1.0.0-alpha+2", "1.0.0+1", "1.0.0-alpha+2"),
				Entry("1.0.0-10a > 1.0.0-2", "1.0.0-10a", "1.0.0-2"),
				Entry("1.0.0-0alpha1 > 1.0.0-1", "1.0.0-0alpha1", "1.0.0-1"),
				Entry("1.0.0-dev.5114f85 > 1.0.0-dev.6", "1.0.0-dev.5114f85", "1.0.0-dev.6"),
				Entry("1.0.0-- > 1.0.0-1", "1.0.0--", "1.0.0-1"),
				Entry("1.0.0-100000000000000000000 > 1.0.0-99999999999999999999", "1.0.0-100000000000000000000", "1.0.0-99999999999999999999"),
			)
		})

		Describe("when s == o", func() {
			DescribeTable(
				"it should return 0",
				func(a, b string) {
					semverA, err := semver.Parse(a)
					Expect(err).ShouldNot(HaveOccurred())
					semverB, err := semver.Parse(b)
					Expect(err).ShouldNot(HaveOccurred())

					actual := semverA.CompareTo(*semverB)
					Expect(actual).To(Equal(0))
				},
				Entry("0.0.0 == 0.0.0", "0.0.0", "0.0.0"),
				Entry("1.1.1 == 1.1.1", "1.1.1", "1.1.1"),
				Entry("1.0.0-rc.1 == 1.0.0-rc.1", "1.0.0-rc.1", "1.0.0-rc.1"),
				Entry("1.0.0-rc.1+123 == 1.0.0-rc.1+42", "1.0.0-rc.1+123", "1.0.0-rc.1+42"),
				Entry("1.0.0+123 == 1.0.0+42", "1.0.0+123", "1.0.0+42"),
				Entry("1.0.0 == 1.0.0+42", "1.0.0", "1.0.0+42"),
			)
		})
	})

	Describe("func (s SemVer) Equal(o SemVer) bool", func() {
		Describe("when s is equal to o", func() {
			DescribeTable(
				"it should return true",
				func(a, b string) {
					semverA, err := semver.Parse(a)
					Expect(err).ShouldNot(HaveOccurred())
					semverB, err := semver.Parse(b)
					Expect(err).ShouldNot(HaveOccurred())

					actual := semverA.Equal(*semverB)
					Expect(actual).To(BeTrue())
				},
				Entry("1.1.1 == 1.1.1", "1.1.1", "1.1.1"),
				Entry("1.0.0-rc.1 == 1.0.0-rc.1", "1.0.0-rc.1", "1.0.0-rc.1"),
				Entry("1.0.0-rc.1+123 == 1.0.0-rc.1+123", "1.0.0-rc.1+123", "1.0.0-rc.1+123"),
				Entry("1.0.0+1.2.3 == 1.0.0+1.2.3", "1.0.0+1.2.3", "1.0.0+1.2.3"),
			)
		})

		Describe("when s is not equal to o", func() {
			DescribeTable(
				"it should return false",
				func(a, b string) {
					semverA, err := semver.Parse(a)
					Expect(err).ShouldNot(HaveOccurred())
					semverB, err := semver.Parse(b)
					Expect(err).ShouldNot(HaveOccurred())

					actual := semverA.Equal(*semverB)
					Expect(actual).To(BeFalse())
				},
				Entry("1.0.0 != 2.0.0", "1.0.0", "2.0.0"),
				Entry("2.0.0 != 2.1.0", "2.0.0", "2.1.0"),
				Entry("2.1.0 != 2.1.1", "2.1.0", "2.1.1"),
				Entry("1.0.0-alpha != 1.0.0", "1.0.0-alpha", "1.0.0"),
				Entry("1.0.0-alpha != 1.0.0-alpha.1", "1.0.0-alpha", "1.0.0-alpha.1"),
				Entry("1.0.0-alpha.1 != 1.0.0-alpha.beta", "1.0.0-alpha.1", "1.0.0-alpha.beta"),
				Entry("1.0.0+1 != 1.0.0+2", "1.0.0+1", "1.0.0+2"),
				Entry("1.0.0 != 1.0.0+1", "1.0.0", "1.0.0+1"),
			)
		})
	})

	Describe("func (s SemVer) String() string", func() {
		Describe("when s is a valid SemVer struct", func() {
			DescribeTable(
				"it should return the correct semver string",
				func(major, minor, patch int, preRelease, buildMetadata, expected string) {
					s := semver.SemVer{
						Major:         uint(major),
						Minor:         uint(minor),
						Patch:         uint(patch),
						PreRelease:    splitDotSeparatedString(preRelease),
						BuildMetadata: splitDotSeparatedString(buildMetadata),
					}
					actual := s.String()
					Expect(actual).To(Equal(expected))
				},
				Entry("0.0.1", 0, 0, 1, "", "", "0.0.1"),
				Entry("0.1.0", 0, 1, 0, "", "", "0.1.0"),
				Entry("1.0.0", 1, 0, 0, "", "", "1.0.0"),
				Entry("10.10.10", 10, 10, 10, "", "", "10.10.10"),
				Entry("1.0.0-alpha", 1, 0, 0, "alpha", "", "1.0.0-alpha"),
				Entry("1.0.0-alpha+001", 1, 0, 0, "alpha", "001", "1.0.0-alpha+001"),
				Entry("1.0.0-beta+exp.sha.5114f85", 1, 0, 0, "beta", "exp.sha.5114f85", "1.0.0-beta+exp.sha.5114f85"),
				Entry("1.0.0-x.7.z.92", 1, 0, 0, "x.7.z.92", "", "1.0.0-x.7.z.92"),
				Entry("1.0.0+20130313144700", 1, 0, 0, "", "20130313144700", "1.0.0+20130313144700"),
			)
		})
	})
})

func splitDotSeparatedString(s string) []string {
	if s == "" {
		return []string{}
	}

	return strings.Split(s, ".")
}
