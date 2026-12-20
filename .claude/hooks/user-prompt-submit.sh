#!/bin/sh
# .claude/hooks/user-prompt-submit.sh
# Triggered when user submits prompt — opportunity to inject context.
# POSIX sh, one jq call, SLO < 100ms (.claude/PERFORMANCE.md § 3).
# Hints point at the agent that covers the subject and the folder to read;
# they never ask for several agents in parallel (delegation criterion in CLAUDE.md).
set -eu

INPUT=$(cat)
PROMPT=$(printf '%s' "$INPUT" | jq -r '.prompt // ""' 2>/dev/null || echo "")

# Auto-detect intent and inject context hints (output to stdout = added to prompt)
HINTS=""

case "$PROMPT" in
    *trade*|*FXTrade*)
        HINTS="$HINTS\n📌 Context hint: Trade work is covered by the fx-domain agent; check .base/flows/trade/ and .base/rules/trade.md." ;;
esac

case "$PROMPT" in
    *CLS*|*PayIn*)
        HINTS="$HINTS\n📌 Context hint: CLS work is covered by the cls-settlement agent; check .base/flows/cls_settlement/ for canonical flows." ;;
esac

case "$PROMPT" in
    *BACEN*|*DEC*|*IOF*)
        HINTS="$HINTS\n📌 Context hint: BACEN compliance is covered by the bacen-compliance agent; check .base/rules/comp.md, .base/flows/compliance/ and the cambio-bcb corpus (RKNW.368) in ../knowledge/plataforma/cambio-bcb/." ;;
esac

case "$PROMPT" in
    *ontology*|*TTL*)
        HINTS="$HINTS\n📌 Context hint: Ontology work is covered by the ontology-shacl agent; check .base/ontology/." ;;
esac

[ -n "$HINTS" ] && printf '%b\n' "$HINTS"
exit 0
