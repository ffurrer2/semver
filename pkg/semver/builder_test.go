// SPDX-License-Identifier: MIT

package semver_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ffurrer2/semver/v2/pkg/semver"
)

var _ = Describe("semver:", func() {
	Describe("type Builder struct", func() {
		DescribeTable(
			"it should build the correct SemVer struct",
			func(builder *semver.Builder, major, minor, patch int, preRelease, buildMetadata []string) {
				actual, ok := builder.Build()
				Expect(ok).To(BeTrue())
				Expect(actual).To(Equal(&semver.SemVer{
					Major:         uint(major),
					Minor:         uint(minor),
					Patch:         uint(patch),
					PreRelease:    preRelease,
					BuildMetadata: buildMetadata,
				}))
			},
			Entry("NewBuilder", semver.NewBuilder(), 0, 0, 0, []string{}, []string{}),
			Entry("Major", semver.NewBuilder().Major(42), 42, 0, 0, []string{}, []string{}),
			Entry("Minor", semver.NewBuilder().Minor(42), 0, 42, 0, []string{}, []string{}),
			Entry("Patch", semver.NewBuilder().Patch(42), 0, 0, 42, []string{}, []string{}),
			Entry("PreRelease", semver.NewBuilder().PreRelease([]string{"alpha", "1"}), 0, 0, 0, []string{"alpha", "1"}, []string{}),
			Entry("PreReleaseField", semver.NewBuilder().PreReleaseField("alpha"), 0, 0, 0, []string{"alpha"}, []string{}),
			Entry("BuildMetadata", semver.NewBuilder().BuildMetadata([]string{"2020.01.01", "1"}), 0, 0, 0, []string{}, []string{"2020.01.01", "1"}),
			Entry("BuildMetadataField", semver.NewBuilder().BuildMetadataField("2020.01.01"), 0, 0, 0, []string{}, []string{"2020.01.01"}),
			Entry(
				"all fields",
				semver.NewBuilder().Major(1).Minor(2).Patch(3).PreReleaseField("alpha").BuildMetadataField("2020.01.01"),
				1, 2, 3, []string{"alpha"}, []string{"2020.01.01"},
			),
		)
	})
})
