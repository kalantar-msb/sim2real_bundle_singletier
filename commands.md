# Experiment Package

## Workflow overview

```
simulate (run.sh)
    └── compare results (compare.sh)
            └── sim2real prepare (prepare.py)
                    ├── [manual] translate algorithm via /sim2real-translate skill
                    └── assemble + gate
                            └── deploy (deploy.py)
                                    └── collect results (deploy.py collect)
```

| Phase | Tool | What it does |
|-------|------|--------------|
| Simulate | `run.sh` | Runs BLIS sim for all policy × workload combinations; writes `results/` |
| Compare | `compare.sh` | Prints a summary table from `results/` |
| Prepare | `prepare.py` | Translates algorithm + assembles Kubernetes YAMLs via a 6-phase state machine |
| Deploy | `deploy.py` | Submits a Tekton PipelineRun to the cluster |
| Collect | `deploy.py collect` | Polls PipelineRun status; copies result CSVs from the cluster PVC to `workspace/runs/` |

## 0. Bundle Structure

This repository is a **sim2real bundle** — a self-contained package for evolving an algorihtm using the BLIS simulator, then transferring and validating it on a real cluster. The layout follows a fixed convention:

```
.
├── algorithm/              # Plugin source files (Go) — one file per variant
├── workloads/              # Workload definitions (YAML) — one file per scenario
├── results/                # Simulation output — written by run.sh, read by compare.sh
├── workspace/              # Sim2real pipeline working directory
│   ├── context/            #   Assembled context documents (SHA-cached)
│   ├── runs/               #   Per-run artifacts: translated files, cluster YAMLs, collected results
│   └── setup_config.json   #   One-time cluster setup output (registry, namespace)
├── llm-d-inference-scheduler/  # Git submodule — target scheduler codebase
├── run.sh                  # Runs BLIS simulation across all policy × workload combinations
├── compare.sh              # Prints comparison table from results/
├── transfer.yaml           # Sim2real transfer spec: algorithm source, baseline, workloads, hints
├── config.md               # BLIS simulation calibration (hardware, throughput, token distributions)
├── env_defaults.yaml       # Default environment values for the sim2real pipeline
├── gaie_context.md         # GAIE framework context fed to the translation step
└── llm-d-inference-scheduler-context.md  # Scheduler codebase context for translation
```

The `transfer.yaml` file is the bundle's manifest. It names the algorithm source file, the baseline variant, the workload set, and any hint/context files the translation step should receive.

---

## Creating a bundle

## Using a bundle

All commands are run from this repo's root. See [Environment Variables](#environment-variables) at the end for required setup.


### 1. Prerequisites

Create a virtual environment and install Python dependencies for the sim2real framework:

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -r $SIM2REAL/requirements.txt
```

Activate the virtual environment at the start of each session before running any pipeline commands:

```bash
source .venv/bin/activate
```

---

### 2. Simulation (BLIS)

Run the 12-scenario simulation comparing GAIE-legacy vs Quintic Admission:

```bash
bash run.sh
```

This produces result files in `results/` — one per policy × workload combination.

After runs complete, view the comparison table:

```bash
bash compare.sh
```

---

### 3. Sim2Real Transfer Pipeline

#### 3a. One-time cluster setup

Run once per cluster (idempotent — safe to re-run):

```bash
python $SIM2REAL/pipeline/setup.py --run <run>
```

If the cluster is already set up, you can add `--no-cluster` option.

Registry and namespace are read from environment variables or prompted interactively. Outputs: `workspace/setup_config.json`

#### 3b. Prepare (translate + assemble)

```bash
python $SIM2REAL/pipeline/prepare.py
```

This is a 6-phase state machine:

| Phase | Action |
|-------|--------|
| 1 | Validate `transfer.yaml` and prerequisites |
| 2 | Assemble context document (SHA-cached) |
| 3 | **Checkpoint** — writes `skill_input.json` and exits |
| 4 | Assembly — generates `values.yaml` and cluster YAMLs |
| 5 | Write `run_summary.md` |
| 6 | Gate — enter `d` to mark READY TO DEPLOY |

**Phase 3 requires manual translation.** After phase 3 exits, run the `/sim2real-translate` skill in  Code:

```bash
claude --dangerously-skip-permissions --add-dir $SIM2REAL
```

Use skill:

```
/sim2real-translate
```

or (also tried)

```
/sim2real-translate also translate algorithms/algorithm_control.go and include both
```

Finally, re-run `prepare.py` to continue from phase 4:

```bash
python $SIM2REAL/pipeline/prepare.py
```

#### Useful subcommands

```bash
# Check current phase state
python $SIM2REAL/pipeline/prepare.py status

# Force full regeneration (ignores cached state)
python $SIM2REAL/pipeline/prepare.py --force

# Re-run assembly only (phases 4–6, translation must already exist)
python $SIM2REAL/pipeline/prepare.py assemble
```

#### 3c. Deploy

Submit the full experiment (baseline + treatment) as a Tekton PipelineRun:

```bash
python $SIM2REAL/pipeline/deploy.py
```

```bash
python $SIM2REAL/pipeline/deploy.py run
```

```bash
python $SIM2REAL/pipeline/deploy.py status
```

Deploy baseline and treatment independently:

```bash
python $SIM2REAL/pipeline/deploy.py --package baseline treatment
```

Skip EPP image rebuild (reuse existing image, e.g. after a failed PipelineRun):

```bash
python $SIM2REAL/pipeline/deploy.py --skip-build-epp
```

Dry run (print kubectl commands without applying):

```bash
python $SIM2REAL/pipeline/deploy.py --dry-run
```

#### 3d. Collect results

Poll PipelineRun status and extract results from the cluster PVC:

```bash
python $SIM2REAL/pipeline/deploy.py collect
```

Results are written to `workspace/runs/<run>/results/{baseline,treatment}/<workload>/`.

Collect a specific package only:

```bash
python $SIM2REAL/pipeline/deploy.py collect --package treatment
```

---

### 4. Run Management

```bash
# List all runs
python $SIM2REAL/pipeline/run.py list

# Inspect a specific run
python $SIM2REAL/pipeline/run.py inspect <run>

# Switch active run and sync translated files into llm-d-inference-scheduler/
python $SIM2REAL/pipeline/run.py switch <run>
```

---

## Appendix: Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `SIM2REAL` | Path to the sim2real framework checkout | `/path/to/inference-sim/sim2real` |
| `NAMESPACE` | Kubernetes namespace (read by `setup.py` automatically) | `kalantar` |
| `REGISTRY` | Container image registry (prompted by `setup.py` if unset) | `ghcr.io/kalantar` |
| `HF_TOKEN` | Hugging Face API token (read by `setup.py` automatically) | — |
| `QUAY_ROBOT_USERNAME` | Registry push username (read by `setup.py` automatically) | — |
| `QUAY_ROBOT_TOKEN` | Registry push token (read by `setup.py` automatically) | — |


# Appendix: Rerunning translation

To rerun the `/sim2real-translate` skill clean up artifacts from previous executions:

In the experiment repo, for run $RUN:

Remove generated outputs + reset the relevant state phases:

```shell
rm -rf workspace/runs/$RUN/generated
rm -f workspace/runs/$RUN/translation_output.json
rm -rf workspace/runs/$RUN/snapshots
rm -rf workspace/runs/$RUN/review
```

Reset `state.json` — clear `baseline_derivation`, `treatment_derivation`, and `translate` phases:

```shell
python3 -c "
import json
from pathlib import Path
state_path = Path('workspace/runs/$RUN/.state.json')
state = json.loads(state_path.read_text())
for phase in ('baseline_derivation', 'treatment_derivation', 'translate'):
    state.get('phases', {}).pop(phase, None)
state_path.write_text(json.dumps(state, indent=2))
print('Reset phases: baseline_derivation, treatment_derivation, translate')
"
```

This preserves your context cache (Phase 2) so it doesn't re-assemble the context document, but re-runs the config derivation and translation from
scratch. Then just invoke /sim2real-translate.

# Overview: Algorithm Discovery

## 1. Initialize

## 2. Discover (sim)

## 3. Validate (sim2real)


To add a Git submodules (using `llm-d-inference-scheduler` as an example):

```shell
git submodule add https://github.com/llm-d/llm-d-inference-scheduler llm-d-inference-scheduler
cd llm-d-inference-scheduler
git checkout v0.7.1
cd ..
git add .gitmodules llm-d-inference-scheduler
git commit -m "Add llm-d-inference-scheduler submodule at v0.7.1"
```

# Notes on `transfer.yaml`

- `scenario`: descriptive name
- `algorithm.source`: algorithm/<source>
- `baseline`:
- `workloads`: `for w in $(ls workloads); do echo "- $w"; done`
- `hints.files`: README.md
- `hints.text`:
- `context.files`:

config
vllm config and arguments
workloads - same
run/compare - go to simulation directory
real - results, generated, cluster, state.json, anlays....
