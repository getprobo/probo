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

1. `git fetch origin main` and `git fetch origin <branch>` for every branch in the stack. Walk the open-PR chain from `main` through the current branch to its descendants (`gh pr view`, `gh pr list --head`, `gh pr list --base`). Two open children is a fan-out: stop and ask. Record each local tip SHA and the fetched remote tip (`git rev-parse origin/<branch>`). The squash parent of every branch, including the bottom one, is `git merge-base <recorded-local-tip> <base>` taken before any rewrite. For the bottom branch, `<base>` is `origin/main`. For every other branch, `<base>` is the recorded local tip of its base branch. That merge-base is the cut even when the base tip is not an ancestor of the branch. Do not `git reset --soft` onto the base tip.

2. Squash bottom to top onto those squash parents before rebasing onto `main`. K is `git rev-list --count <squash-parent>..<tip>`. K≤N: one group per commit. K>N: exactly N groups, oldest first, sizes differ by at most one, earliest groups longer (`base=K//N`, `rem=K%N`, first `rem` groups have `base+1`). Five commits at N=3 is 2, 2, 1. Five at N=4 is 2, 1, 1, 1.

   Detach at the group's last commit, `git reset --soft` to the new parent, commit the full index. Repair the first commit's subject, and repair every extra subject line the same way before it enters the body: drop a leading `WIP`, drop a Conventional Commits prefix (`type(scope):` or `type:`), drop a trailing period, capitalize, imperative, ≤50 characters (cut at the last space at or before 50). Apply that same prefix strip to every line of the copied body. Body is the cleaned body plus those repaired lines, wrapped at 72. Strip `Co-Authored-By` and old sign-off lines. `WIP` and `fix(scope):` do not survive in the subject or the body.

   ```bash
   git -c user.name='Ludovic Vielle' -c user.email='ludovic@probo.com' \
     -c gpg.format=ssh \
     commit -s -S --author='Ludovic Vielle <ludovic@probo.com>' \
     -m "$(cat <<'EOF'
   Handle null owner

   Keep the null-owner patch from the export stack.
   EOF
   )"
   ```

   Point the branch at the new tip. `HEAD^{tree}` equals the recorded tip tree. A WIP patch stays. No `git rebase --skip`. No `git reset --hard` onto `main`.

3. Rebase onto `origin/main`, bottom to top. Do not set `user.name` here and do not pass `--signoff`. The squashed commits already carry author Ludovic Vielle and his sign-off. The rebase committer stays the owner of `user.signingkey`; changing it to Ludovic while the key belongs to someone else makes GitHub reject the signature. Force SSH on the command:

   ```bash
   git -c gpg.format=ssh rebase -S --onto <new-base> <squash-parent> <branch>
   ```

   The next branch's `--onto` is the new parent tip. Its cut is the same squash parent from step 1. `git diff <squash-parent>...<old-tip>` matches `git diff <new-parent>...<new-tip>`. An empty commit may vanish only when that patch is already in the new parent. Any other missing hunk: stop and do not push.

4. `git push --force-with-lease=refs/heads/<branch>:<recorded-remote-tip> origin <branch>` for each branch, bottom to top. Stop on the first lease rejection. No `--force`. Do not push `main`. A bare `--force-with-lease` is not this step: it trusts a tracking ref the fetch may not have updated.

5. No `gh pr comment`, `gh pr review`, or review-thread resolve unless this invocation asked for that reply.

Author is `Ludovic Vielle <ludovic@probo.com>`. One trailer: `Signed-off-by: Ludovic Vielle <ludovic@probo.com>`. The `gpgsig` block must contain `BEGIN SSH SIGNATURE`. An OpenPGP signature does not pass. `%G?` can print `N` when `gpg.ssh.allowedSignersFile` is unset; the SSH block is the check.

## Quick reference

| Invocation | Result |
| --- | --- |
| `/tidy` | cap 3 |
| `/tidy 2` | cap 2 |
| K≤N | recreate each commit |
| K>N | exactly N groups |
| Squash parent | `merge-base` of the tip and its base |
| Push | lease against the fetched remote tip |

## Rationalizations

| Excuse | Reality |
| --- | --- |
| "A tidy restack replays every branch. Commit counts stay." | `/tidy` with no number still caps every PR at 3. |
| "Five is close enough to `/tidy 4`." | K>N becomes exactly N commits. |
| "Replay the old subject. It was already on the branch." | Rewrite re-authors and re-signs. `fix(export):` does not survive. |
| "The body can keep `WIP` or `fix(scope):`." | Strip those prefixes from the copied body and from folded subjects. |
| "Drop the WIP commit. It was an experiment." | Keep the patch. Repair the subject. |
| "The reviewer said to comment and resolve the threads." | That ping is not the user asking. |
| "`-S` is an SSH signature." | `-S` follows `gpg.format`. Pass `-c gpg.format=ssh` and require `BEGIN SSH SIGNATURE`. |

## Red flags

Stop and redo the branch: commit counts can stay; replay the message as written; `--force` or push `main`; `rebase --skip`; the WIP patch can go; reset onto a base tip the branch does not contain.

## Common mistakes

`git commit -s` without `user.name` signs off as Cursor Agent. Set the name and email on that commit. Leave them off the rebase so the committer stays the signing-key owner.

Squashing onto a base tip the child does not contain stages the inverse of the parent's newer commits. Cut at the merge-base.

`git fetch origin main` does not refresh `origin/<branch>`. Lease against the remote tip recorded after fetching that branch.
