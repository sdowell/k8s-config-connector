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

import "testing"

func TestNormalizeDebianComputeImage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "debian-11 image version",
			in:   `"selfLink": "https://www.googleapis.com/compute/v1/projects/debian-cloud/global/images/debian-11-bullseye-v20231010"`,
			want: `"selfLink": "https://www.googleapis.com/compute/v1/projects/debian-cloud/global/images/debian-12-bookworm-v20261023"`,
		},
		{
			name: "debian-12 newer image version",
			in:   `"name": "debian-12-bookworm-v20261202"`,
			want: `"name": "debian-12-bookworm-v20261023"`,
		},
		{
			name: "image family URL and 404 message",
			in: "GET https://compute.googleapis.com/compute/v1/projects/debian-cloud/global/images/debian-11?alt=json\n" +
				`"message": "The resource 'projects/debian-cloud/global/images/debian-11' was not found"` + "\n" +
				`GET https://compute.googleapis.com/compute/v1/projects/debian-cloud/global/images/family/debian-11?alt=json` + "\n" +
				`"sourceImage": "projects/debian-cloud/global/images/family/debian-11"`,
			want: "GET https://compute.googleapis.com/compute/v1/projects/debian-cloud/global/images/debian-12?alt=json\n" +
				`"message": "The resource 'projects/debian-cloud/global/images/debian-12' was not found"` + "\n" +
				`GET https://compute.googleapis.com/compute/v1/projects/debian-cloud/global/images/family/debian-12?alt=json` + "\n" +
				`"sourceImage": "projects/debian-cloud/global/images/family/debian-12"`,
		},
		{
			name: "short ref and compute#image response",
			in: "{\n  \"family\": \"debian-11\",\n  \"kind\": \"compute#image\",\n  \"name\": \"debian-11-bullseye-v20231010\"\n}\n" +
				`"new": "debian-cloud/debian-11"`,
			want: "{\n  \"family\": \"debian-12\",\n  \"kind\": \"compute#image\",\n  \"name\": \"debian-12-bookworm-v20261023\"\n}\n" +
				`"new": "debian-cloud/debian-12"`,
		},
		{
			name: "license URL",
			in:   `"https://www.googleapis.com/compute/v1/projects/debian-cloud/global/licenses/debian-11-bullseye"`,
			want: `"https://www.googleapis.com/compute/v1/projects/debian-cloud/global/licenses/debian-12-bookworm"`,
		},
		{
			name: "notebooks debian-11 images untouched",
			in: `"https://www.googleapis.com/compute/v1/projects/click-to-deploy-images/global/licenses/c2d-dl-platform-debian-11"` + "\n" +
				`"name": "workbench-instances-v20230404-debian-11-py310"` + "\n" +
				"{\n  \"family\": \"debian-11\",\n  \"project\": \"debian-cloud\"\n}",
			want: `"https://www.googleapis.com/compute/v1/projects/click-to-deploy-images/global/licenses/c2d-dl-platform-debian-11"` + "\n" +
				`"name": "workbench-instances-v20230404-debian-11-py310"` + "\n" +
				"{\n  \"family\": \"debian-11\",\n  \"project\": \"debian-cloud\"\n}",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeDebianComputeImage(tc.in); got != tc.want {
				t.Errorf("normalizeDebianComputeImage() =\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestNormalizeJSONTimestampField(t *testing.T) {
	fn := normalizeJSONTimestampField("hotToStandardTime")
	in := "{\n  \"backup\": {\n    \"hotToStandardTime\": \"2028-04-30T12:00:00Z\"\n  },\n  \"updateMask\": \"hotToStandardTime\"\n}"
	want := "{\n  \"backup\": {\n    \"hotToStandardTime\": \"2024-04-01T12:34:56.123456Z\"\n  },\n  \"updateMask\": \"hotToStandardTime\"\n}"
	if got := fn(in); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestNormalizeDiscoveryEngineLicenseConfigDates(t *testing.T) {
	in := "{\n  \"endDate\": {\n    \"day\": 15,\n    \"month\": 9,\n    \"year\": 2026\n  },\n  \"startDate\": {\n    \"day\": 15,\n    \"month\": 8,\n    \"year\": 2026\n  }\n}"
	want := "{\n  \"endDate\": {\n    \"day\": 15,\n    \"month\": 9,\n    \"year\": 2028\n  },\n  \"startDate\": {\n    \"day\": 15,\n    \"month\": 8,\n    \"year\": 2028\n  }\n}"
	if got := normalizeDiscoveryEngineLicenseConfigDates(in); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
