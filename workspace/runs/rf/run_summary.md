**Run Summary: `rf`**
Generated: 2026-05-06T17:16:02.947798+00:00 | Scenario: admission_control

**Algorithm**
- Source: `algorithm/admission.go`
- Description: Binary quintic admission control: protected (priority>=0) always admit, droppable (priority<0) reject with probability min(sat^5*300, 1.0)

**Translation**
- Plugin type: `quintic-shed-admitter`
- Files created: `pkg/plugins/admission/quintic_shed_admitter.go`, `pkg/plugins/admission/quintic_shed_admitter_test.go`
- Files modified: `pkg/plugins/register.go`
- Review: 1/1 after 1 rounds

**Packages**

- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-blindspot-mid-baseline/pipelinerun-blindspot-mid-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-blindspot-mid-treatment/pipelinerun-blindspot-mid-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-blindspot-under-baseline/pipelinerun-blindspot-under-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-blindspot-under-treatment/pipelinerun-blindspot-under-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-chatbot-mid-baseline/pipelinerun-chatbot-mid-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-chatbot-mid-treatment/pipelinerun-chatbot-mid-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-chatbot-under-baseline/pipelinerun-chatbot-under-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-chatbot-under-treatment/pipelinerun-chatbot-under-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-codecompletion-mid-baseline/pipelinerun-codecompletion-mid-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-codecompletion-mid-treatment/pipelinerun-codecompletion-mid-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-codecompletion-under-baseline/pipelinerun-codecompletion-under-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-codecompletion-under-treatment/pipelinerun-codecompletion-under-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w1-mid-baseline/pipelinerun-w1-mid-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w1-mid-treatment/pipelinerun-w1-mid-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w1-under-baseline/pipelinerun-w1-under-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w1-under-treatment/pipelinerun-w1-under-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w2-mid-baseline/pipelinerun-w2-mid-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w2-mid-treatment/pipelinerun-w2-mid-treatment.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w2-under-baseline/pipelinerun-w2-under-baseline.yaml`
- `/Users/kalantar/projects/go.workspace/src/github.com/kalantar-msb/sim2real_bundle_singletier/workspace/runs/rf/cluster/wl-w2-under-treatment/pipelinerun-w2-under-treatment.yaml`

**Workloads**

- blindspot_mid (x1)
- blindspot_under (x1)
- chatbot_mid (x1)
- chatbot_under (x1)
- codecompletion_mid (x1)
- codecompletion_under (x1)
- w1_mid (x1)
- w1_under (x1)
- w2_mid (x1)
- w2_under (x1)

**Checklist**
- [x] Translation complete
- [x] Assembly complete
- [x] validate-assembly passed

**Verdict: READY TO DEPLOY**
