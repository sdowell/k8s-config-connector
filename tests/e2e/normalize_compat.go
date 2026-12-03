// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package e2e

import (
	"regexp"
	"strings"

	"github.com/GoogleCloudPlatform/k8s-config-connector/mockgcp/mockgcpregistry"
)

var (
	// Matches dated Debian 11/12 Compute Engine public image names (e.g. debian-11-bullseye-v20231010, debian-12-bookworm-v20261202).
	reDebianImageVersion = regexp.MustCompile(`debian-(?:11-bullseye|12-bookworm)-v\d{8}`)
	// Matches Compute Engine image family / direct image URLs and short refs for retired debian-cloud/debian-11.
	reDebianImageFamilyPath = regexp.MustCompile(`projects/debian-cloud/global/images/family/debian-11([^-\w]|$)`)
	reDebianImagePath       = regexp.MustCompile(`projects/debian-cloud/global/images/debian-11([^-\w]|$)`)
	reDebianShortRef        = regexp.MustCompile(`debian-cloud/debian-11([^-\w]|$)`)
	reDebianLicense         = regexp.MustCompile(`global/licenses/debian-11-bullseye([^-\w]|$)`)
	// Matches the "family" field inside a Compute Engine compute#image response object
	// (JSON keys are sorted by PrettifyJSON so "family" immediately precedes "kind": "compute#image").
	reDebianComputeImageFamily = regexp.MustCompile(`"family": "debian-11",(\s*)"kind": "compute#image"`)

	// Matches DiscoveryEngine LicenseConfig startDate/endDate blocks so bumping the year in
	// fixtures does not require re-recording existing real-GCP logs.
	reDiscoveryEngineDateYear = regexp.MustCompile(`("(?:startDate|endDate)": \{\s*"day": \d+,\s*"month": \d+,\s*"year": )\d{4}`)
)

// fixtureCompatNormalizers returns symmetric string normalizers passed to CompareGoldenFile
// (so they apply to both the captured log and the golden log on disk). This allows updating
// test fixtures for retired GCP VM images or expired timestamps without re-recording all
// existing real-GCP _http.log golden files.
func fixtureCompatNormalizers(testName string) []func(string) string {
	normalizers := []func(string) string{
		normalizeDebianComputeImage,
	}

	lowerName := strings.ToLower(testName)
	if strings.Contains(lowerName, "backupdrbackupvault") {
		normalizers = append(normalizers, normalizeJSONTimestampField("effectiveTime"))
	}
	if strings.Contains(lowerName, "bigtablebackup") {
		normalizers = append(normalizers,
			normalizeJSONTimestampField("expireTime"),
			normalizeJSONTimestampField("hotToStandardTime"),
		)
	}
	if strings.Contains(lowerName, "secretmanager") {
		normalizers = append(normalizers, normalizeJSONTimestampField("nextRotationTime"))
	}
	if strings.Contains(lowerName, "discoveryengineuserstore") {
		normalizers = append(normalizers, normalizeDiscoveryEngineLicenseConfigDates)
	}

	return normalizers
}

// normalizeDebianComputeImage canonicalizes retired Debian 11 Compute Engine public image
// references (and dated Debian 12 image names) to a canonical Debian 12 form without touching
// unrelated image names such as Notebooks workbench images.
func normalizeDebianComputeImage(s string) string {
	s = reDebianImageVersion.ReplaceAllString(s, "debian-12-bookworm-v20261023")
	s = reDebianImageFamilyPath.ReplaceAllString(s, "projects/debian-cloud/global/images/family/debian-12${1}")
	s = reDebianImagePath.ReplaceAllString(s, "projects/debian-cloud/global/images/debian-12${1}")
	s = reDebianShortRef.ReplaceAllString(s, "debian-cloud/debian-12${1}")
	s = reDebianLicense.ReplaceAllString(s, "global/licenses/debian-12-bookworm${1}")
	s = reDebianComputeImageFamily.ReplaceAllString(s, `"family": "debian-12",${1}"kind": "compute#image"`)
	return s
}

// normalizeJSONTimestampField returns a normalizer that replaces RFC3339 timestamp values
// for the given JSON key (at any nesting depth) with the standard placeholder timestamp.
func normalizeJSONTimestampField(field string) func(string) string {
	re := regexp.MustCompile(`"` + regexp.QuoteMeta(field) + `": "\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})"`)
	replacement := `"` + field + `": "` + mockgcpregistry.PlaceholderTimestamp + `"`
	return func(s string) string {
		return re.ReplaceAllString(s, replacement)
	}
}

func normalizeDiscoveryEngineLicenseConfigDates(s string) string {
	return reDiscoveryEngineDateYear.ReplaceAllString(s, "${1}2028")
}
