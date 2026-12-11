#!/usr/bin/env bash
# Usage: file.sh labels | file.sh create S01 [S06...] | file.sh refresh S01 [...]
# create: parent + 5 stage sub-issues, linked and chained. refresh: regenerate and edit all bodies.
set -euo pipefail
cd "$(dirname "$0")/../../.."
REPO=dineshsalunke/todo
DIR=.claude/fleet/i01
IDS=$DIR/ids.tsv
BACKLOG=docs/plan/backlog.md
STORIES=docs/plan/stories.md
TMP=${TMPDIR:-/tmp}/i01-body.$$
touch "$IDS"
STAGES="gherkin openapi dbml e2e impl"

stage_title() { case $1 in
  gherkin) echo "Gherkin features";; openapi) echo "OpenAPI spec + codegen";;
  dbml) echo "DBML schema";; e2e) echo "e2e tests";; impl) echo "Implementation";; esac; }
prev_stage() { case $1 in openapi) echo gherkin;; dbml) echo openapi;; e2e) echo dbml;; impl) echo e2e;; esac; }
next_stage() { case $1 in gherkin) echo openapi;; openapi) echo dbml;; dbml) echo e2e;; e2e) echo impl;; esac; }

num() { awk -F'\t' -v k="$1" '$1==k{print $2}' "$IDS"; }
gid() { awk -F'\t' -v k="$1" '$1==k{print $3}' "$IDS"; }

row() { awk -F'|' -v c="$1" '$1==c{print}' $DIR/slices.psv; }
field() { row "$1" | cut -d'|' -f"$2"; }
brow() { awk -F'|' -v c="$1" '{x=$2; gsub(/ /,"",x)} x==c{print}' $BACKLOG; }
trim() { sed -e 's/^ *//' -e 's/ *$//' -e 's/\*\*//g'; }
btitle_full() { brow "$1" | cut -d'|' -f3 | trim; }
btitle() { if [ "$1" = S01 ]; then btitle_full "$1" | sed 's/:.*//'; else btitle_full "$1"; fi; }
bstories() { brow "$1" | cut -d'|' -f4 | trim; }
bdeps() { brow "$1" | cut -d'|' -f5 | trim; }
milestone() { awk -v c="$1" '/^## M[0-9]/{m=substr($2,2,1)} {x=$0; if (x ~ "^\\| "c" \\|") {print m; exit}}' $BACKLOG; }
msnum() { echo $(( $1 + 1 )); }
lane_of() { field "$1" 4; }

ref() { # slice code -> "#n Title" or "CODE Title (not filed yet)"
  local n; n=$(num "$1:parent")
  if [ -n "$n" ]; then echo "#$n $1 $(btitle "$1")"; else echo "$1 $(btitle "$1" 2>/dev/null) (issue not filed yet)"; fi; }

deps_text() { # resolve a depends cell
  local d="$1" out="" tok
  for tok in $(echo "$d" | tr ',' ' ' | sed 's/design phase/DESIGN/; s/job queue spike/SPIKE-4/; s/observability spike/SPIKE-11/'); do
    case $tok in
      S[0-9]*) out="$out- $(ref "$tok")\n";;
      M[0-9]*) out="$out- every slice of milestone $tok\n";;
      DESIGN) out="$out- the design phase (issues #5 architecture, #6 Gherkin setup, #7 OpenAPI setup, #8 DBML setup, #9 test plan)\n";;
      SPIKE-4) out="$out- the job queue spike (#4)\n";;
      SPIKE-11) out="$out- the observability spike (#11)\n";;
    esac
  done
  printf "%b" "${out:-- nothing\n}"; }

blocks_text() { # slices whose depends mention code
  local out="" c
  for c in $(awk -F'|' '/^\| S[0-9]/{x=$2; gsub(/ /,"",x); d=$5; if (d ~ "(^|[^0-9A-Za-z])"CODE"([^0-9]|$)") print x}' CODE="$1" $BACKLOG); do
    out="$out- $(ref "$c")\n"; done
  printf "%b" "${out:-- nothing in the current backlog\n}"; }

stories_people() { # US-xx lines + criteria
  local u
  for u in $(echo "$1" | tr ',' ' ' | tr -d ' ' | sed 's/US-/ US-/g'); do
    awk -v id="$u" '
      $0 ~ "^\\*\\*"id" " {f=1; t=$0; gsub(/\*\*/,"",t); print "### " t; next}
      f && /^\*\*US-/ {exit} f && /^(## |### |---)/ {exit}
      f && NF {print}' $STORIES
    echo
  done; }

people_stage_text() { case $1 in
  gherkin) echo "Write the plain-language scenarios (Given / When / Then) that describe how this slice must behave. Everyone agrees on these first; all later work is checked against them.";;
  openapi) echo "Describe the HTTP endpoints this slice adds in the OpenAPI spec, and generate the code stubs from it. This fixes the contract between clients and the service.";;
  dbml) echo "Describe the database tables and columns this slice needs in the DBML schema, so the data model is reviewed before code is written.";;
  e2e) echo "Turn the Gherkin scenarios into automated end-to-end tests that call the real API. They fail until the feature is built, and they prove it works once it is.";;
  impl) echo "Build the feature through every layer (transport, endpoint, service, storage) until the tests pass.";; esac; }

stage_inputs() { # $1 stage $2 area $3 slug
  local f="features/$2/$3.feature"
  case $1 in
    gherkin) echo "- docs/plan/stories.md (stories listed above), docs/plan/features.md, docs/plan/backlog.md, PLAN.md
- existing features/**/*.feature (match style and step wording)";;
    openapi) echo "- $f
- docs/plan/stories.md (stories above)
- docs/api/openapi.yaml (existing spec; keep the shared error shape: code, message, field details)";;
    dbml) echo "- $f
- docs/api/openapi.yaml (the paths of this slice)
- docs/db/schema.dbml (existing tables)";;
    e2e) echo "- $f
- docs/api/openapi.yaml
- docs/db/schema.dbml
- the e2e harness set up by the test-plan issue (#9)";;
    impl) echo "- $f, docs/api/openapi.yaml, docs/db/schema.dbml
- the e2e tests from the previous stage
- generated code from the OpenAPI stage
- docs/plan/architecture notes (issue #5) for service boundaries";;
  esac; }

stage_outputs() { # $1 stage $2 area $3 slug $4 openapi $5 tables
  case $1 in
    gherkin) echo "- features/$2/$3.feature (one Scenario per acceptance criterion, including each error case)";;
    openapi) echo "- docs/api/openapi.yaml: paths \`$4\`, request and response schemas, error responses
- generated server/client code (location set by the OpenAPI tooling issue #7)";;
    dbml) echo "- docs/db/schema.dbml: tables \`$5\`, with types, keys, indexes and notes
- migration file(s) are written in the implementation stage, not here";;
    e2e) echo "- e2e tests covering every Scenario in features/$2/$3.feature (location set by the test-plan issue #9)";;
    impl) echo "- Go code for transport, endpoint, service and store for this slice (layout set by the architecture issue #5)
- migration(s) matching docs/db/schema.dbml
- unit tests next to the code";;
  esac; }

stage_dod() { case $1 in
  gherkin) echo "- [ ] Feature file exists and is valid Gherkin
- [ ] One Scenario per acceptance criterion of the stories above, error cases included
- [ ] Wording matches existing features
- [ ] Reviewed by the supervisor or user
- [ ] Committed by explicit pathspec";;
  openapi) echo "- [ ] Every Scenario's request and response is expressible in the spec
- [ ] Shared error shape reused
- [ ] Spec validates with the project's OpenAPI linter (tool set by issue #7)
- [ ] Codegen run; generated code committed
- [ ] Committed by explicit pathspec";;
  dbml) echo "- [ ] Every field in the spec has a column or an explicit reason it has none
- [ ] Keys, unique constraints, indexes and soft-delete column present
- [ ] DBML parses (tool set by issue #8)
- [ ] Committed by explicit pathspec";;
  e2e) echo "- [ ] Each Scenario has a runnable test
- [ ] Tests fail for the right reason before implementation
- [ ] Tests are independent and clean up their data
- [ ] Committed by explicit pathspec";;
  impl) echo "- [ ] All e2e tests for this slice pass
- [ ] Unit tests added and passing
- [ ] Code follows the architecture issue (#5) and the conventions cards (\`conv cards <paths>\`)
- [ ] OpenAPI and DBML still match the code
- [ ] Parent issue checklist ticked; PR or commit SHAs recorded in the issue
- [ ] Committed by explicit pathspec";;
  esac; }

stage_verify() { case $1 in
  gherkin) echo "ls features/\$AREA/\$SLUG.feature; grep -c '^ *Scenario' features/\$AREA/\$SLUG.feature   # lint command set by issue #6";;
  openapi) echo "grep -n '<path>' docs/api/openapi.yaml   # linter and codegen commands set by issue #7";;
  dbml) echo "grep -n 'Table <name>' docs/db/schema.dbml   # DBML check command set by issue #8";;
  e2e) echo "the e2e run command defined by issue #9 (S01 sets up the runnable service)";;
  impl) echo "the project's build, unit-test and e2e commands (set by S01 and issues #9, #10); all must pass";;
  esac; }

benefits() {
  if [ "$1" = S01 ]; then echo "Operators and every developer: later slices need this base, and operators can see whether the system is healthy."
  else echo "People using the todo API directly or through an integration."; fi; }

render_parent() { # code
  local c=$1 title st deps slug area svc what oa tb lane m
  title=$(btitle "$c"); st=$(bstories "$c"); deps=$(bdeps "$c")
  slug=$(field "$c" 2); area=$(field "$c" 3); lane=$(field "$c" 4); svc=$(field "$c" 5)
  what=$(field "$c" 6); oa=$(field "$c" 7); tb=$(field "$c" 8); m=M$(milestone "$c")
  cat <<EOF
## For people

**What this delivers.** $what

**Who benefits.** $(benefits "$c")

**Done when** (plain words):
$(echo "$st" | tr ',' '\n' | sed 's/ //g' | while read -r u; do awk -v id="$u" '$0 ~ "^\\*\\*"id" "{f=1;next} f&&/^\*\*US-/{exit} f&&/^(## |### |---)/{exit} f&&/^- /{print}' $STORIES; done)
- Every stage below is finished and reviewed, and the feature works end to end.

**Stories**
$(stories_people "$st")

**Stages (in order, each blocked by the one before):**
$(for s in $STAGES; do n=$(num "$c:$s"); echo "1. $(stage_title $s)$([ -n "$n" ] && echo " (#$n)")"; done | awk '{sub(/^1\./, NR".")}1')

---

## For AI agents

- Slice: $c ($title). Milestone: $m. Lane: ${lane#lane:}. Labels: slice, $lane.
- Service: $svc. Service split is confirmed on the board (edge/gateway, identity, todo incl. sharing, notification, media + thumbnail worker); see architecture (issue #5) for details.
- Scope (backlog wording): $(btitle_full "$c").
- Stories: $st (full text in docs/plan/stories.md).
- Slug / area: \`$slug\` / \`$area\`.

### Inputs (read first)
- docs/plan/stories.md, docs/plan/features.md, docs/plan/backlog.md, PLAN.md, .claude/fleet/board.md

### Outputs (written by the sub-issues, never by this parent)
- features/$area/$slug.feature
- docs/api/openapi.yaml: \`$oa\`
- docs/db/schema.dbml: \`$tb\`
- e2e tests, then implementation

### Depends on
$(deps_text "$deps")
### Blocks
$(blocks_text "$c")
### Definition of done
- [ ] All five stage sub-issues closed, in order
- [ ] Every acceptance criterion of $st has a passing e2e scenario
- [ ] OpenAPI and DBML match the implementation

### Constraints
- No Python or Perl for tooling; use Go, shell and Unix tools. Edit files with Edit/Write only.
- Commit by explicit pathspec; never \`git add -A\`, amend, stash or branch.
- Tests are required: no stage closes without its checks.
- Soft-deleted things act as if they do not exist; another user's data returns 404, not 403.
$([ "$c" = S01 ] && echo "- Flag: the backlog text for this slice says single service + docker compose. That is stale: the architecture is microservices on Kubernetes (Kustomize for app manifests; Valkey and MinIO in Docker for local dev). Confirm the scope against issue #5 before the implementation stage.")
$([ "$c" = S06 ] && echo "- Scope note: project and tag fields from US-05 arrive with the project slice (S09) and the tag slice (S11); due date scheduling arrives with the reminders slice (S15). This slice stores title, description, due date and priority only.")

### Verify
Run the commands of the open stage sub-issue. Service: $svc.
EOF
}

render_stage() { # code stage
  local c=$1 s=$2 title st slug area lane svc oa tb p nx pn nn m
  title=$(btitle "$c"); st=$(bstories "$c"); slug=$(field "$c" 2); area=$(field "$c" 3)
  lane=$(field "$c" 4); svc=$(field "$c" 5); oa=$(field "$c" 7); tb=$(field "$c" 8)
  m=M$(milestone "$c"); p=$(prev_stage "$s" 2>/dev/null || true); nx=$(next_stage "$s" 2>/dev/null || true)
  pn=""; nn=""
  [ -n "$p" ] && pn=$(num "$c:$p"); [ -n "$nx" ] && nn=$(num "$c:$s" >/dev/null; num "$c:$nx")
  cat <<EOF
## For people

**What this stage does.** $(people_stage_text "$s")

**Part of:** #$(num "$c:parent") $c $title ($m).
$([ "$c" = S01 ] && [ "$s" != impl ] && echo "
**Note:** this slice has little user-visible behaviour, so this stage is short. It is filed anyway to keep every slice in the same five steps.")

**Done when:**
$(stage_dod "$s" | sed 's/^- \[ \] /- /')

**Stories**
$(stories_people "$st")

---

## For AI agents

- Slice: $c ($title). Stage: ${s} (stage:$s). Lane: ${lane#lane:}. Milestone: $m.
- Service: $svc. Service split is confirmed on the board; see architecture (issue #5).
- Parent: #$(num "$c:parent").
- Blocked by: $([ -n "$pn" ] && echo "#$pn ($(stage_title $p))" || echo "no earlier stage; the parent's slice dependencies apply (see parent)").
- Blocks: $([ -n "$nn" ] && echo "#$nn ($(stage_title $nx))" || echo "closing the parent").

### Inputs
$(stage_inputs "$s" "$area" "$slug")

### Outputs
$(stage_outputs "$s" "$area" "$slug" "$oa" "$tb")

### Definition of done
$(stage_dod "$s")

### Constraints
- No Python or Perl for tooling; use Go, shell and Unix tools. Edit files with Edit/Write only.
- Commit by explicit pathspec only; no \`git add -A\`, amend, stash, branches.
- Tests are required. Do not start until the blocking stage is closed.

### Verify
\`\`\`
$(AREA=$area SLUG=$slug stage_verify "$s" | sed "s/\\\$AREA/$area/g; s/\\\$SLUG/$slug/g")
\`\`\`
EOF
}

gh_create() { # title bodyfile milestone labels...
  local title=$1 bf=$2 ms=$3; shift 3
  local args=() l
  for l in "$@"; do args+=(-f "labels[]=$l"); done
  gh api "repos/$REPO/issues" -f title="$title" -F body=@"$bf" -F milestone="$ms" "${args[@]}" --jq '[.number,.id]|@tsv'
  sleep 2; }

record() { printf '%s\t%s\t%s\n' "$1" "$2" "$3" >> "$IDS"; }

cmd_labels() {
  for s in gherkin:"Write Gherkin features" openapi:"Write OpenAPI spec and run codegen" dbml:"Design DBML schema" e2e:"Write e2e tests" impl:"Implement the slice"; do
    gh label create "stage:${s%%:*}" -R $REPO -d "${s#*:}" -c 1d76db 2>&1 || true; done
  gh label create slice -R $REPO -d "Vertical slice (parent issue)" -c 5319e7 2>&1 || true
  for l in skeleton auth todos finding reminders ops collab media recurring; do
    gh label create "lane:$l" -R $REPO -d "Worker lane: $l" -c bfd4f2 2>&1 || true; done; }

cmd_create() {
  local c s m lane n id title
  for c in "$@"; do
    title=$(btitle "$c"); m=$(msnum "$(milestone "$c")"); lane=$(field "$c" 4)
    if [ -z "$(num "$c:parent")" ]; then
      echo "# placeholder" > "$TMP"
      read -r n id < <(gh_create "$c $title" "$TMP" "$m" slice "$lane")
      record "$c:parent" "$n" "$id"; echo "parent $c -> #$n"
    fi
    local parent; parent=$(num "$c:parent"); local prev=""
    for s in $STAGES; do
      if [ -z "$(num "$c:$s")" ]; then
        echo "# placeholder" > "$TMP"
        read -r n id < <(gh_create "$c $(stage_title $s): $title" "$TMP" "$m" "stage:$s" "$lane")
        record "$c:$s" "$n" "$id"; echo "  stage $s -> #$n"
        gh api "repos/$REPO/issues/$parent/sub_issues" -F sub_issue_id="$id" --jq .number >/dev/null; sleep 2
        if [ -n "$prev" ]; then
          gh api "repos/$REPO/issues/$n/dependencies/blocked_by" -F issue_id="$(gid "$c:$prev")" --jq .number >/dev/null; sleep 2
        fi
      fi
      prev=$s
    done
  done
  cmd_refresh "$@"; }

cmd_refresh() {
  local c s
  for c in "$@"; do
    render_parent "$c" > "$TMP"; gh issue edit "$(num "$c:parent")" -R $REPO --body-file "$TMP" >/dev/null; sleep 2
    for s in $STAGES; do
      render_stage "$c" "$s" > "$TMP"; gh issue edit "$(num "$c:$s")" -R $REPO --body-file "$TMP" >/dev/null; sleep 2
    done
    echo "refreshed $c"
  done; }

cmd=$1; shift
case $cmd in labels) cmd_labels;; create) cmd_create "$@";; refresh) cmd_refresh "$@";; render) render_parent "$1"; echo =====; render_stage "$1" "${2:-gherkin}";; esac
rm -f "$TMP"
