# PLAN: announcing go2cs, Reddit first

> **For the owner's review. Refreshed December 29, 2026.** This branch, `claude/launch`, is for planning. It is never merged to master and
> never shown on the site. The plan before this one, with the longer thoughts on every venue, is
> [`PLAN-launch-2026-11-14.md`](PLAN-launch-2026-11-14.md).

<!-- 2026-12-29 (COORD, the owner's order of the same day: update the plan, Reddit first, still after the latest release, with time to
     review). Read that day: 404 stars, 162 open issues on GitHub (nearly all opened by the project itself), community profile 100 %,
     latest release nuget-1.26.12.2. Reddit does not let an automated reader in, so its rules below come from others and are marked so. -->

## In short

1. **Nothing is posted before go.\* 1.26.12.3 is out** (the owner, December 28).
2. **Reddit comes next: r/dotnet first, r/golang some days later.** Two different texts, not one text twice.
3. **The owner writes and posts every word.** Nobody else posts, votes or answers anywhere.
4. **r/golang needs one check first.** Its rules are said to ban AI-generated posts, comments *and linked projects*. See below.

## What is done

| When | Where | What |
|:--|:--|:--|
| December 26 and 28 | NuGet and GitHub | 1.26.12.1 and 1.26.12.2 |
| December 27 | Gophers Slack, `#show-and-tell` | the owner's post |
| December 28 | nugetgo.net | 25 Go modules as packages, built on 1.26.12.2 |

Done as well from the old plan's list: the code of conduct, the four public proof repositories (TypeScript, SQLite twice, client-go), a
first page written for newcomers, and "Did AI write this?" in the owner's own words.

## r/golang: read this before anything else

Several pages about Reddit quote this rule of r/golang:

> No GPT or other AI-generated content is allowed as posts, post targets, or comments.

A *post target* is what the post links to. Agents have co-authored about four in five of go2cs's commits, and our own page says so. A
strict moderator could remove the post for that alone. Smaller projects are also said to belong in a weekly "Small Projects" thread.
**Neither could be read on Reddit itself**, so the owner should look: the rules in the sidebar of
[r/golang](https://www.reddit.com/r/golang/), and those of [r/dotnet](https://www.reddit.com/r/dotnet/).

If the rule stands as quoted, there are three ways:

| Way | For | Against |
|:--|:--|:--|
| **A. Ask the moderators first** (recommended) | no surprise; a yes protects the post | an answer can take days, or not come |
| B. The weekly thread | small risk | few readers |
| C. Leave r/golang out | no risk; Gophers Slack has been told | loses the readers who can judge Go's semantics best |

A short message to the moderators is in [`drafts/reddit-golang.md`](drafts/reddit-golang.md).

**This also changes how the texts are used.** A post or an answer that an AI wrote breaks that rule by itself. So the r/golang page holds
facts to write from, not a post to paste. For r/dotnet there is a full draft, and it too will do better in the owner's own words.

## When

Dates are the owner's. Each step waits for the one before it.

| Step | What | Who |
|:--|:--|:--|
| Now | review the drafts; look at the rules of both subreddits; send the question to r/golang's moderators | the owner |
| Release | 1.26.12.3 is published and tested from nuget.org on every system | COORD; the owner signs |
| A day or two later | the 25 module packages for 1.26.12.3. **Post after them:** until then `NU1107` can meet a newcomer | C2; the owner signs |
| The day before | every link, number and command of the draft is run again with the published release | C5 |
| **Day 1: r/dotnet** | Tuesday to Thursday, about 9 AM US Eastern (8 AM Central). January 5 at the earliest | the owner |
| Days 1 to 3 | answers; faults that readers find go ahead of other work | the owner; the lanes |
| **r/golang** | two days later at the earliest, and only if day 1 left the time | the owner |

**Pick days with three free hours after posting.** The first questions come quickly, and answers in the first hours count most.

**Why r/dotnet first:** its readers can use go2cs today, and what they trip on can be fixed before Go's own experts look at it.

## Before the first post

| # | What must be true | Now |
|:--|:--|:--|
| 1 | 1.26.12.3 is published, and its test from nuget.org is green on every system | in its last tests |
| 2 | the module packages are published for 1.26.12.3 | follows the release |
| 3 | C5 has run the drafts' commands and opened their links with the published release | the day before |
| 4 | the owner has read the rules of the subreddit, that day | open |
| 5 | the owner has read the answers and changed them to his voice | open |
| 6 | no open issue says that a program gives a wrong result with no error, for something the post names | checked the day before |

## While a post is up

- Answer each real question once, short, and grant first what is true in it. Link the page with the detail.
- Do not argue. One civil answer to a hostile comment, or none.
- A real fault: say thanks, ask for the smallest Go that shows it, and give the link to
  [open an issue](https://github.com/ritchiecarroll/go2cs/issues/new/choose). COORD puts it ahead of other work.
- Ask nobody to vote or to comment. Do not post it again if it sinks or is removed.
- Licensing, only when asked: [the license page](https://github.com/ritchiecarroll/go2cs/blob/master/LICENSING.md), in one sentence.

**Help for the owner:** paste a comment to COORD, and facts and links come back within minutes. The words of the answer stay the
owner's. The reader programs of the November plan ([`AGENTS-venue-watch.md`](AGENTS-venue-watch.md)) were never set up. Reddit refuses
automated readers, so they are left out.

## The drafts

| File | For | State |
|:--|:--|:--|
| [`drafts/reddit-dotnet.md`](drafts/reddit-dotnet.md) | r/dotnet | **new, for review** |
| [`drafts/reddit-golang.md`](drafts/reddit-golang.md) | r/golang: the message to the moderators, and facts to write from | **new, for review** |
| [`drafts/announcement-long.md`](drafts/announcement-long.md), [`drafts/announcement-short.md`](drafts/announcement-short.md) | the general text of December, approved by the owner, and its short form | from C5 |
| [`drafts/questions.md`](drafts/questions.md) | five hard questions with answers | from C5, for review |
| [`drafts/replies.md`](drafts/replies.md) | answers to every other question that can be expected | brought up to date |
| [`drafts/show-hn.md`](drafts/show-hn.md), [`drafts/short-posts.md`](drafts/short-posts.md) | Hacker News, newsletters | old; written again when their time comes |

## Later

**Hacker News and the newsletters wait.** One thing at a time, and Reddit will show what people trip on. A good moment would be the move to
Go 1.27, which is the next large release.

## Decisions for the owner

1. **r/golang:** ask the moderators first, the weekly thread, or leave it out?
2. **The example in the r/dotnet post:** Kubernetes' client from C# (as drafted), or a small Go program beside its C#?
3. **The sentence on AI:** near the top (as drafted), or at the end? It will be asked in any case, and it reads better said first.
