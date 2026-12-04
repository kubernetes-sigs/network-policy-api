/*
Copyright 2025 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package crdtest

import (
	"bufio"
	"context"
	"embed"
	"path"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
)

var (
	//go:embed testdata/*/*
	testData embed.FS
)

const (
	testDataDir = "testdata"

	// experimentalSuffix marks test cases that exercise experimental-only
	// fields or validations. They are skipped unless the installed CRDs are
	// the experimental channel.
	experimentalSuffix = ".experimental.yaml"

	// expectedErrorMarker is a YAML comment that every invalid test case
	// must carry, e.g.
	//
	//	# expectedError: Start port must be less than End port
	//
	// The test asserts that the API server error contains this substring,
	// so that a case cannot pass by being rejected for an unrelated reason.
	expectedErrorMarker = "# expectedError:"
)

// loadYAML from the given embedded test case.
func loadYAML(fs embed.FS, name string) (*unstructured.Unstructured, string, error) {
	b, err := fs.ReadFile(name)
	if err != nil {
		return nil, "", err
	}
	obj := &unstructured.Unstructured{}
	dec := yaml.NewYAMLOrJSONDecoder(strings.NewReader(string(b)), 4096)
	if err := dec.Decode(&obj); err != nil {
		return nil, "", err
	}
	return obj, string(b), nil
}

// expectedError returns the substring declared via expectedErrorMarker in
// the test case text, or "" if none is declared.
func expectedError(text string) string {
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if s, ok := strings.CutPrefix(line, expectedErrorMarker); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// skipIfExperimental skips test cases for experimental-only validations
// when the installed CRDs are not the experimental channel.
func skipIfExperimental(t *testing.T, fileName string) {
	t.Helper()
	if strings.HasSuffix(fileName, experimentalSuffix) && globals.crdChannel != "experimental" {
		t.Skipf("Skipping experimental test case on %q CRDs", globals.crdChannel)
	}
}

func TestValid(t *testing.T) {
	const dir = "valid"

	entries, err := testData.ReadDir(path.Join(testDataDir, dir))
	if err != nil {
		t.Fatalf("ReadDir() = %v, want nil", err)
	}
	for _, e := range entries {
		filePath := path.Join(testDataDir, dir, e.Name())
		obj, text, err := loadYAML(testData, filePath)
		if err != nil {
			t.Fatalf("loadYAML(%s) = %v, want nil\nYAML was:\n%s", filePath, err, text)
		}
		t.Run(obj.GetName(), func(t *testing.T) {
			skipIfExperimental(t, e.Name())
			if err := globals.k8sClient.Create(context.Background(), obj); err != nil {
				t.Fatalf("Create() = %v, want nil\nYAML was:\n%s", err, text)
			}
			if err := globals.k8sClient.Delete(context.Background(), obj); err != nil {
				t.Fatalf("Delete() = %v, want nil\nYAML was:\n%s", err, text)
			}
		})
	}
}

func TestInvalid(t *testing.T) {
	const dir = "invalid"

	entries, err := testData.ReadDir(path.Join(testDataDir, dir))
	if err != nil {
		t.Fatalf("ReadDir() = %v, want nil", err)
	}
	for _, e := range entries {
		filePath := path.Join(testDataDir, dir, e.Name())
		obj, text, err := loadYAML(testData, filePath)
		if err != nil {
			t.Fatalf("loadYAML(%s) = %v, want nil\nYAML was:\n%s", filePath, err, text)
		}
		t.Run(obj.GetName(), func(t *testing.T) {
			want := expectedError(text)
			if want == "" {
				t.Fatalf("%s: missing %q comment declaring the expected validation error", filePath, expectedErrorMarker)
			}
			skipIfExperimental(t, e.Name())
			err := globals.k8sClient.Create(context.Background(), obj)
			t.Logf("Create() = %v", err)
			if err == nil {
				t.Fatalf("Create() = nil, want error containing %q\nYAML was:\n%s", want, text)
			}
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("Create() = %v, want error containing %q\nYAML was:\n%s", err, want, text)
			}
		})
	}
}
