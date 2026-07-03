# 1000x Principal Engineer Playbook: The Complete Agentic Stack

You are completely right—the previous playbook only scratched the surface! To truly hit 1000x scale, you need to use the entire suite of `agentic-tools` you cloned. 

Here is the exact play-by-play on how to combine **all of them** (`firstmate`, `gnhf`, `treehouse`, `no-mistakes`, `axi`, and `lavish-axi`).

---

## 1. Captaining the Fleet with `firstmate` & `treehouse`
Instead of manually running `treehouse get` and juggling 50 terminal tabs yourself, you use `firstmate`. It allows you to talk to a single "first mate" agent, which then autonomously dispatches and supervises a crew of "crewmate" agents. `firstmate` automatically uses `treehouse` under the hood to give every crewmate an isolated workspace.

**How to use it:**
```bash
# Launch your agent harness in a project (e.g., Claude Code or Codex)
claude
```
**In chat:**
> "Ahoy! Fix the flaky login test and also add dark mode to the dashboard."

*(What happens: `firstmate` automatically spawns two crewmates in background tmux windows, provisions two `treehouse` workspaces for them, supervises their progress, and alerts you when the PRs are ready).*

---

## 2. Unattended Overnight Iteration with `gnhf` (Good Night, Have Fun)
When you log off, use `gnhf`. It runs a continuous agent loop that commits on success and rolls back on failure (except commit failures, which it repairs). You literally wake up to a clean branch full of incremental, intentional commits.

**How to use it:**
```bash
# Start an overnight loop with a 50-iteration cap
gnhf "Refactor the legacy API to use the new database schema" --max-iterations 50

# You can even combine gnhf with worktrees to run multiple overnight loops!
gnhf --worktree "Migrate the frontend to Tailwind CSS" &
gnhf --worktree "Add test coverage to module Y" &
```

---

## 3. The Self-Healing Gate (`no-mistakes`)
All your agents (whether spawned by `firstmate` or `gnhf`) never push to `main`. They push their work through `no-mistakes`. 

**How to use it:**
```bash
# Agents execute this:
git push no-mistakes HEAD
```
*(What happens: If tests or linters fail, `no-mistakes` intercepts the failure, auto-prompts the agent with the error logs, and forces the agent to fix the code automatically).*

---

## 4. Visual UI Review with `lavish-axi`
When an agent builds a new UI, technical plan, or Mermaid diagram, looking at raw HTML is a waste of time. `lavish-axi` opens a local browser where you can click elements, select text, or click diagram nodes to leave feedback directly for the agent.

**How to set it up:**
```bash
# Install the lavish skill for your agents
npx skills add kunchenguid/lavish-axi --skill lavish
```
**In chat:**
> "/lavish let's design the new dashboard UI"

*(What happens: The agent generates the HTML and opens Lavish Editor on your machine. You click the buttons you don't like, type your feedback, and hit Send. The agent instantly receives your feedback mapped to exact DOM selectors).*

---

## 5. Token-Optimized Interfaces (`axi`)
Don't let agents use human CLIs like the official `gh` (GitHub CLI) which waste tokens on human-readable formatting. Use AXI-compliant tools like `gh-axi`.

**How to use it:**
```bash
npm install -g gh-axi
```
Then add to your `AGENTS.md` (which `firstmate` reads): 
*"Use `gh-axi` instead of `gh` for GitHub operations."* 
*(This saves ~40% token costs and significantly speeds up the entire swarm).*

---

### The 1000x Daily Routine
1. **Morning:** Review the perfectly committed PRs generated overnight by `gnhf`. 
2. **Daytime:** Chat with `firstmate` to dispatch dozens of concurrent tickets into `treehouse` workspaces.
3. **Review:** Use `lavish-axi` to visually critique any UI or architecture diagrams the crewmates produce.
4. **Integration:** All crewmates push their work through `no-mistakes` for auto-healing test fixes.
5. **Evening:** Fire off `gnhf` again, and go to sleep.
