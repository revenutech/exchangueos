// Package exchangeos_chart tests the Helm chart's rendered output.
package exchangeos_chart

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type container struct {
	Name            string `yaml:"name"`
	SecurityContext struct {
		SeccompProfile struct {
			Type string `yaml:"type"`
		} `yaml:"seccompProfile"`
	} `yaml:"securityContext"`
}

type podSpec struct {
	SecurityContext struct {
		SeccompProfile struct {
			Type string `yaml:"type"`
		} `yaml:"seccompProfile"`
	} `yaml:"securityContext"`
	Containers     []container `yaml:"containers"`
	InitContainers []container `yaml:"initContainers"`
}

type podTemplate struct {
	Spec podSpec `yaml:"spec"`
}

type manifest struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		Template    podTemplate `yaml:"template"`
		JobTemplate struct {
			Spec struct {
				Template podTemplate `yaml:"template"`
			} `yaml:"spec"`
		} `yaml:"jobTemplate"`
	} `yaml:"spec"`
}

// podOf returns the pod template of a workload kind, or nil.
func podOf(m manifest) *podSpec {
	switch m.Kind {
	case "Deployment", "StatefulSet", "DaemonSet", "Job":
		return &m.Spec.Template.Spec
	case "CronJob":
		return &m.Spec.JobTemplate.Spec.Template.Spec
	}
	return nil
}

// checkSeccomp returns the workloads missing RuntimeDefault at pod or container level.
func checkSeccomp(rendered []byte) (workloads int, missing []string, err error) {
	dec := yaml.NewDecoder(bytes.NewReader(rendered))
	for {
		var m manifest
		if err := dec.Decode(&m); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, nil, err
		}
		pod := podOf(m)
		if pod == nil {
			continue
		}
		workloads++
		if pod.SecurityContext.SeccompProfile.Type != "RuntimeDefault" {
			missing = append(missing, m.Kind+"/"+m.Metadata.Name+" (pod)")
		}
		for _, c := range append(pod.Containers, pod.InitContainers...) {
			if c.SecurityContext.SeccompProfile.Type != "RuntimeDefault" {
				missing = append(missing, m.Kind+"/"+m.Metadata.Name+"/"+c.Name)
			}
		}
	}
	return workloads, missing, nil
}

// MS-024s 1.1 (RTSK.024.2401.01, Annex X CI 1.5): every workload of the chart
// runs with seccompProfile RuntimeDefault at pod and container level.
func TestChart_SeccompRuntimeDefault(t *testing.T) {
	t.Parallel()
	helm, err := exec.LookPath("helm")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("helm not found in CI")
		}
		t.Skip("helm not installed")
	}
	dir, err := filepath.Abs(".")
	require.NoError(t, err)
	out, err := exec.CommandContext(t.Context(), helm, "template", "t", dir).CombinedOutput()
	require.NoError(t, err, string(out))

	n, missing, err := checkSeccomp(out)
	require.NoError(t, err)
	require.GreaterOrEqual(t, n, 2, "api Deployment and erasure-worker CronJob rendered")
	require.Empty(t, missing)
}

// The checker itself refuses a workload without the field (controle negativo).
func TestCheckSeccomp_DetectsMissing(t *testing.T) {
	t.Parallel()
	const doc = `kind: Deployment
metadata: {name: x}
spec:
  template:
    spec:
      securityContext: {seccompProfile: {type: RuntimeDefault}}
      containers:
        - name: a
          securityContext: {}
---
kind: Service
metadata: {name: s}
`
	n, missing, err := checkSeccomp([]byte(doc))
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, []string{"Deployment/x/a"}, missing)
}
