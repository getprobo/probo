---
name: tidy
description: Use when the user invokes /tidy, asks to squash or restack the current pull-request stack onto main, or a stacked rebase, lease push, dropped patch, or GitHub review reply is in play.
---

# Tidy a pull-request stack

## Overview

`/tidy` caps every pull request in the current stack, then restacks that stack onto `main`. The cap is the invocation's number, or 3 when there is no number. Each branch's patch survives.

**Violating the letter of the rules is violating the spirit of the rules.**

## When to use

Use this when the user types `/tidy` or `/tidy <n>`, or asks to squash, restack, or lease-push the stack that contains the current branch. Skip it for an unstacked branch with no cap, and when the only ask is a GitHub reply.

## Procedure

N is a positive integer. `/tidy` sets N=3. `/tidy 2` sets N=2. Any other token: stop and ask. Restack without the cap is not `/tidy`.

1. `git fetch origin main`. Walk the open-PR chain from `main` through the current branch to its descendants (`gh pr view`, `gh pr list --head`, `gh pr list --base`). Two open children is a fan-out: stop and ask. Record each tip SHA. The bottom parent SHA is `git merge-base <recorded-tip> origin/main` before any rewrite. Every other parent SHA is the recorded tip of its base branch, not the branch name after that branch moves.

2. Squash bottom to top onto those parent SHAs before rebasing onto `main`. K is `git rev-list --count <parent>..<tip>`. K≤N: one group per commit. K>N: exactly N groups, oldest first, sizes differ by at most one, earliest groups longer (`base=K//N`, `rem=K%N`, first `rem` groups have `base+1`). Five commits at N=3 is 2, 2, 1. Five at N=4 is 2, 1, 1, 1.

   Detach at the group's last commit, `git reset --soft` to the new parent, commit the full index. Repair the first commit's subject, and repair every extra subject line the same way before it enters the body: drop a leading `WIP`, drop a Conventional Commits prefix (`type(scope):` or `type:`), drop a trailing period, capitalize, imperative, ≤50 characters (cut at the last space at or before 50). Body is that commit's body plus those repaired lines, wrapped at 72. Strip `Co-Authored-By` and old sign-off lines. `WIP` and `fix(scope):` do not survive in the subject or the body.

   ```bash
   git -c user.name='Ludovic Vielle' -c user.email='ludovic@probo.com' \
     commit -s -S --author='Ludovic Vielle <ludovic@probo.com>' \
     -m "$(cat <<'EOF'
   Handle null owner

   Keep the null-owner patch from the export stack.
   EOF
   )"
   ```

   Point the branch at the new tip. `HEAD^{tree}` equals the recorded tip tree. A WIP patch stays. No `git rebase --skip`. No `git reset --hard` onto `main`.

3. Rebase onto `origin/main`, bottom to top, with the same `user.name` and `user.email`. `git rebase -S --onto <new-base> <recorded-parent> <branch>`. Do not pass `--signoff`. The next branch's `--onto` is the new parent tip; its cut is the recorded old parent tip. `git diff <old-parent>...<old-tip>` matches `git diff <new-parent>...<new-tip>`. An empty commit may vanish only when that patch is already in the new parent. Any other missing hunk: stop and do not push.

4. `git push --force-with-lease origin <branch>` for each branch, bottom to top. Stop on the first lease rejection. No `--force`. Do not push `main`.

5. No `gh pr comment`, `gh pr review`, or review-thread resolve unless this invocation asked for that reply.

Author is `Ludovic Vielle <ludovic@probo.com>`. One trailer: `Signed-off-by: Ludovic Vielle <ludovic@probo.com>`. Require a `gpgsig` block in `git cat-file commit <sha>`. `%G?` can print `N` when `gpg.ssh.allowedSignersFile` is unset; the block is the check.

## Quick reference

| Invocation | Result |
| --- | --- |
| `/tidy` | cap 3 |
| `/tidy 2` | cap 2 |
| K≤N | recreate each commit |
| K>N | exactly N groups |
| Push | `--force-with-lease`, one branch at a time |

## Rationalizations

| Excuse | Reality |
| --- | --- |
| "A tidy restack replays every branch. Commit counts stay." | `/tidy` with no number still caps every PR at 3. |
| "Five is close enough to `/tidy 4`." | K>N becomes exactly N commits. |
| "Replay the old subject. It was already on the branch." | Rewrite re-authors and re-signs. `fix(export):` does not survive. |
| "The folded subject in the body can keep `WIP` or `fix(scope):`." | Repair every line that lands in the message, not only the subject. |
| "Drop the WIP commit. It was an experiment." | Keep the patch. Repair the subject. |
| "The reviewer said to comment and resolve the threads." | That ping is not the user asking. |

## Red flags

Stop and redo the branch: commit counts can stay; replay the message as written; `--force` or push `main`; `rebase --skip`; the WIP patch can go.

## Common mistakes

`git commit -s` without `user.name` signs off as Cursor Agent. Set the name and email on that command.

Squashing onto a moved parent branch pulls that parent's commits into this PR. Cut at the recorded parent SHA.

`git fetch` then `--force` is not a lease. Use `--force-with-lease`.
