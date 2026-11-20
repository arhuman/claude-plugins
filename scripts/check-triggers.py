#!/usr/bin/env python3
"""Lexical trigger check: routing of the eval prompts and collisions between descriptions.

A free, deterministic approximation of how the model picks a skill, command or
agent from its description (TF-IDF cosine over stemmed words). It cannot judge
meaning, which `make eval` does for tokens; it catches the two failures that
dominate trigger bugs: a description missing the words users say, and two
descriptions saying the same thing.

- Routing: every `tool_used` grader of plugins/10x/evals/*/case.yaml naming a
  10x component is replayed against its prompt. A positive grader passes when
  one named component ranks in the top 3; a `max: 0` grader passes when the
  named component does not rank first. Misses are printed; more than
  MAX_MISSES fails. The misses left are agent cases the words cannot separate;
  lower MAX_MISSES when one is fixed, never raise it to absorb a new one.
- Collisions: two components outside one family whose descriptions score
  PAIR_MAX or more fail. A family is an agent and a skill it preloads, a
  command and a skill it cites, two commands citing the same skill, or a name
  contained in the other (docker, docker-agent).

Sentences routing elsewhere ("Not for X: use Y", "For pushing, use push") are
dropped before scoring: they carry the other component's vocabulary.
Exit 0 clean, 1 failure, 0 with a SKIP line when PyYAML is missing.
"""

import math
import re
import sys
from pathlib import Path

try:
    import yaml
except ImportError:
    print("SKIP triggers: run make tools to install pyyaml into .venv (CI always does)")
    sys.exit(0)

MAX_MISSES = 3
PAIR_MAX = 0.50
TOP_K = 3

STOP = set(
    "a an and are as at be by for from in into is it its of on or that the this to use used "
    "using when with without not your you do does any every each only one their them then than "
    "which who what how via per can will may must should".split()
)


def stem(word):
    for suffix in ("ings", "ing", "ies", "ied", "es", "ed", "s"):
        if len(word) > len(suffix) + 3 and word.endswith(suffix):
            return word[: -len(suffix)]
    return word


def words(text):
    return [stem(w) for w in re.findall(r"[a-z0-9]+", text.lower()) if w not in STOP and len(w) > 1]


def frontmatter(path):
    match = re.match(r"---\n(.*?)\n---", path.read_text(), re.S)
    return (yaml.safe_load(match.group(1)) if match else None) or {}


def own_sentences(description):
    keep = []
    for sentence in re.split(r"(?<=[.!?])\s+", description):
        if re.match(r"\s*(Not for|Not a|Never)\b", sentence):
            continue
        if re.search(r"\buse (the )?(built-in )?`?/?[a-z][a-z0-9-]*`?( skill| agent| command)?[.;]?\s*$", sentence):
            continue
        keep.append(sentence)
    return " ".join(keep)


def load(plugin):
    docs = {}
    for path in sorted(plugin.glob("skills/*/SKILL.md")):
        docs["10x:" + path.parent.name] = frontmatter(path).get("description", "")
    for path in sorted(plugin.glob("commands/*.md")):
        docs.setdefault("10x:" + path.stem, frontmatter(path).get("description", ""))
    for path in sorted(plugin.glob("agents/*.md")):
        docs["10x:" + path.stem] = frontmatter(path).get("description", "")
    return docs


def families(plugin, names):
    pairs, wraps = set(), {}
    for path in plugin.glob("agents/*.md"):
        preload = frontmatter(path).get("skills") or []
        for skill in preload.split() if isinstance(preload, str) else preload:
            pairs.add(frozenset(("10x:" + path.stem, "10x:" + skill)))
    for path in plugin.glob("commands/*.md"):
        body, command = path.read_text(), "10x:" + path.stem
        for name in names:
            bare = re.escape(name.split(":")[1])
            if name != command and re.search(rf"`{bare}`|\b{bare}\b skill|skills/{bare}/", body):
                pairs.add(frozenset((command, name)))
                wraps.setdefault(name, set()).add(command)
    for commands in wraps.values():
        pairs.update(frozenset((a, b)) for a in commands for b in commands if a != b)
    for a in names:
        for b in names:
            if a != b and a.split(":")[1] in b.split(":")[1]:
                pairs.add(frozenset((a, b)))
    return pairs


def main(root):
    plugin = root / "plugins/10x"
    docs = load(plugin)
    names = list(docs)
    tokens = {n: words(n.split(":")[1].replace("-", " ") + " " + own_sentences(docs[n])) for n in names}
    df = {}
    for n in names:
        for w in set(tokens[n]):
            df[w] = df.get(w, 0) + 1

    def vector(ws):
        counts = {}
        for w in ws:
            if w in df:
                counts[w] = counts.get(w, 0) + 1
        v = {w: c * math.log((1 + len(names)) / (1 + df[w])) for w, c in counts.items()}
        length = math.sqrt(sum(x * x for x in v.values())) or 1
        return {w: x / length for w, x in v.items()}

    def cosine(a, b):
        return sum(x * b.get(w, 0) for w, x in a.items())

    vectors = {n: vector(tokens[n]) for n in names}
    failed = False

    family = families(plugin, names)
    worst = (0.0, "", "")
    for i, a in enumerate(names):
        for b in names[i + 1 :]:
            if frozenset((a, b)) in family:
                continue
            score = cosine(vectors[a], vectors[b])
            worst = max(worst, (score, a, b))
            if score >= PAIR_MAX:
                print(f"FAIL collision {score:.2f}: {a} and {b} describe the same thing; sharpen one")
                failed = True

    routed, misses = 0, []
    for case in sorted(plugin.glob("evals/*/case.yaml")):
        spec = yaml.safe_load(case.read_text())
        query = vector(words(spec["execution"]["prompt"]))
        ranking = sorted(names, key=lambda n: -cosine(query, vectors[n]))
        for grader in spec.get("graders", []):
            if grader.get("type") != "tool_used":
                continue
            named = [f"10x:{m}" for m in re.findall(r"10x:([a-z-]+)", grader.get("input_match", ""))]
            named = [n for n in named if n in docs]
            if not named:
                continue
            rank = min(ranking.index(n) + 1 for n in named)
            negative = grader.get("max") == 0
            if (rank > 1) if negative else (rank <= TOP_K):
                routed += 1
            else:
                want = "not first" if negative else f"top {TOP_K}"
                misses.append(f"{case.parent.name}: {'/'.join(named)} ranks {rank}, want {want} (top: {', '.join(ranking[:3])})")

    for miss in misses:
        print(f"miss {miss}")
    if len(misses) > MAX_MISSES:
        print(f"FAIL routing: {len(misses)} misses, at most {MAX_MISSES}; fix the description the new miss names")
        failed = True
    print(
        f"triggers: {routed}/{routed + len(misses)} routed, {len(misses)} misses (max {MAX_MISSES}), "
        f"closest unrelated pair {worst[0]:.2f} {worst[1]} {worst[2]} (max {PAIR_MAX:.2f})"
    )
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent.parent))
