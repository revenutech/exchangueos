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
	AutomountServiceAccountToken *bool `yaml:"automountServiceAccountToken"`
	SecurityContext              struct {
		SeccompProfile struct {
			Type string `yaml:"type"`
		} `yaml:"seccompProfile"`
	} `yaml:"securityContext"`
	Containers     []container `yaml:"containers"`
	InitContainers []container `yaml:"initContainers"`
}

type podTemplate struct {
	Metadata struct {
		Annotations map[string]string `yaml:"annotations"`
	} `yaml:"metadata"`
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
func podOf(m manifest) *podTemplate {
	switch m.Kind {
	case "Deployment", "StatefulSet", "DaemonSet", "Job":
		return &m.Spec.Template
	case "CronJob":
		return &m.Spec.JobTemplate.Spec.Template
	}
	return nil
}

// needsK8sAPI is the Kyverno exception annotation for pods that call the API.
const needsK8sAPI = "revenu.io/needs-k8s-api"

// checkSeccomp returns the workloads missing RuntimeDefault at pod or
// container level, or mounting the ServiceAccount token without need.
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
		tpl := podOf(m)
		if tpl == nil {
			continue
		}
		pod := &tpl.Spec
		workloads++
		// Kyverno require-workload-hardening (Baremetal review of 66dbbb5): no
		// SA token unless the pod declares it talks to the Kubernetes API.
		if tpl.Metadata.Annotations[needsK8sAPI] != "true" &&
			(pod.AutomountServiceAccountToken == nil || *pod.AutomountServiceAccountToken) {
			missing = append(missing, m.Kind+"/"+m.Metadata.Name+" (automountServiceAccountToken)")
		}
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
// runs with seccompProfile RuntimeDefault at pod and container level and
// without the ServiceAccount token (Kyverno require-workload-hardening).
func TestChart_WorkloadHardening(t *testing.T) {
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
      automountServiceAccountToken: false
      securityContext: {seccompProfile: {type: RuntimeDefault}}
      containers:
        - name: a
          securityContext: {}
---
kind: CronJob
metadata: {name: c}
spec:
  jobTemplate:
    spec:
      template:
        spec:
          securityContext: {seccompProfile: {type: RuntimeDefault}}
          containers:
            - name: b
              securityContext: {seccompProfile: {type: RuntimeDefault}}
---
kind: Job
metadata: {name: k}
spec:
  template:
    metadata: {annotations: {revenu.io/needs-k8s-api: "true"}}
    spec:
      securityContext: {seccompProfile: {type: RuntimeDefault}}
      containers:
        - name: d
          securityContext: {seccompProfile: {type: RuntimeDefault}}
---
kind: Service
metadata: {name: s}
`
	n, missing, err := checkSeccomp([]byte(doc))
	require.NoError(t, err)
	require.Equal(t, 3, n)
	require.Equal(t, []string{"Deployment/x/a", "CronJob/c (automountServiceAccountToken)"}, missing)
}
