#!/usr/bin/env bash
# Prompt-driven UI scenarios. Each scenario runs in its own `claude -p` process (agent qa-runner)
# against the demo build; one judge process then scores the rubric items from the saved snapshots.
# Usage: scripts/qa.sh [-j N] [scenario...]   (a scenario is a number, a slug or a path; default: all)
set -euo pipefail
cd "$(dirname "$0")/.."

jobs=2
if [ "${1:-}" = "-j" ]; then jobs=$2; shift 2; fi

all=(qa/scenarios/[0-9]*.md)
if [ $# -eq 0 ]; then
  sel=("${all[@]}")
else
  sel=()
  for a in "$@"; do
    m=$(ls qa/scenarios/ | grep -E "^($a|$(basename "$a" .md))" | head -1 || true)
    [ -n "$m" ] || { echo "no scenario matches: $a" >&2; exit 2; }
    sel+=("qa/scenarios/$m")
  done
fi

echo "building demo"
mkdir -p target
go build -o target/crazyspotify-demo ./cmd/crazyspotify-demo

run="$PWD/qa/results/$(date +%Y%m%d-%H%M%S)"
mkdir -p "$run"

# Preregistration: scenarios are frozen before the run. Record what was run.
{
  echo "commit: $(git rev-parse --short HEAD)"
  if [ -n "$(git status --porcelain qa .claude/agents scripts/qa.sh)" ]; then echo "WARNING: uncommitted changes under qa/, .claude/agents or scripts/qa.sh"; fi
  sha256sum "${sel[@]}"
} > "$run/prereg.txt"

# Split each scenario: the runner gets everything but the Rubric, the judge gets only the Rubric.
for f in "${sel[@]}"; do
  slug=$(basename "$f" .md)
  mkdir -p "$run/$slug/snapshots"
  awk '/^## Rubric/{exit} {print}' "$f" > "$run/$slug/scenario.md"
  awk 'f{print} /^## Rubric/{f=1}' "$f" > "$run/$slug/rubric.md"
done

runner_tools="Bash(qa/drive.sh:*),Read(README.md),Read(docs/**),Read(/$run/**),Edit(/$run/**)"

run_one() {
  local slug=$1 dir="$run/$1"
  QA_RES="$dir" claude -p --agent qa-runner --no-session-persistence \
    --permission-mode dontAsk --setting-sources project --max-budget-usd 3 \
    --allowedTools="$runner_tools" \
    "Run the scenario in $dir/scenario.md. Results directory: $dir" \
    > "$dir/runner.log" 2>&1 || echo "runner exited non-zero" >> "$dir/runner.log"
  QA_RES="$dir" qa/drive.sh stop >/dev/null 2>&1 || true
  echo "done $slug: $(head -1 "$dir/result.md" 2>/dev/null || echo 'no result.md')"
}

echo "running ${#sel[@]} scenario(s), $jobs at a time"
running=0
for f in "${sel[@]}"; do
  run_one "$(basename "$f" .md)" &
  running=$((running + 1))
  if [ "$running" -ge "$jobs" ]; then wait -n || true; running=$((running - 1)); fi
done
wait || true

# Judge: one process, input staged without runner output or checks.
stage="$run/judge-input"
for f in "${sel[@]}"; do
  slug=$(basename "$f" .md)
  mkdir -p "$stage/$slug"
  cp "$run/$slug/rubric.md" "$stage/$slug/rubric.md"
  cp -r "$run/$slug/snapshots" "$stage/$slug/snapshots"
done
ls "$stage" > "$stage/index.txt"
echo "judging"
claude -p --agent qa-judge --no-session-persistence \
  --permission-mode dontAsk --setting-sources project --max-budget-usd 3 \
  --allowedTools="Read(/$stage/**),Edit(/$run/judge.txt)" \
  "Input directory: $stage (index.txt lists the scenario directories). Output file: $run/judge.txt" \
  > "$run/judge.log" 2>&1 || echo "judge exited non-zero" >> "$run/judge.log"

# Summary
{
  echo "# QA run $(basename "$run")"
  echo
  echo '```'; cat "$run/prereg.txt"; echo '```'
  echo
  echo "| Scenario | Verdict | Checks PASS | ISSUES | BLOCKED | Rubric mean (n) |"
  echo "| --- | --- | --- | --- | --- | --- |"
  for f in "${sel[@]}"; do
    slug=$(basename "$f" .md); r="$run/$slug/result.md"
    if [ -f "$r" ]; then
      v=$(sed -n 's/^VERDICT: *//p' "$r" | head -1)
      p=$(grep -cE '^- C[0-9]+ *\| *PASS' "$r" || true)
      i=$(grep -cE '^- C[0-9]+ *\| *ISSUES' "$r" || true)
      b=$(grep -cE '^- C[0-9]+ *\| *BLOCKED' "$r" || true)
    else v="NO RESULT"; p=0; i=0; b=0; fi
    j=$(awk -F'|' -v s="$slug" '$1=="J" && $2==s && $4 ~ /^[1-5]$/ {t+=$4;n++} END{if(n) printf "%.1f (%d)", t/n, n; else print "-"}' "$run/judge.txt" 2>/dev/null || echo "-")
    echo "| $slug | $v | $p | $i | $b | $j |"
  done
  echo
  echo "Runner reports: qa/results/$(basename "$run")/<scenario>/result.md. Judge lines: judge.txt."
} > "$run/summary.md"
cat "$run/summary.md"
