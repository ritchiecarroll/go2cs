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
4. **r/golang gets a post of its own** (the owner, December 29, after reading the rules): led by the eight years, with the help from AI said
   plainly further in, to be judged on its merits.

## What is done

| When | Where | What |
|:--|:--|:--|
| December 26 and 28 | NuGet and GitHub | 1.26.12.1 and 1.26.12.2 |
| December 27 | Gophers Slack, `#show-and-tell` | the owner's post |
| December 28 | nugetgo.net | 25 Go modules as packages, built on 1.26.12.2 |

Done as well from the old plan's list: the code of conduct, the four public proof repositories (TypeScript, SQLite twice, client-go), a
first page written for newcomers, and "Did AI write this?" in the owner's own words.

## r/golang: a gray area, and how we go into it

Pages about Reddit quote this rule: "No GPT or other AI-generated content is allowed as posts, post targets, or comments." The owner has read
the subreddit's rules himself and calls it a gray area. go2cs is not a thing made by a prompt: seven years by hand, then half a year of
work with AI, tested at every step.

So he posts, and the moderators may judge. Three things keep it fair:

- **The post and every answer are in the owner's own words.** For the text itself the rule leaves no gray.
- **The help from AI is said in the post,** clearly, and not at the very end.
- **If it is removed, there is no second try,** only a friendly question about the weekly projects thread.

## When

Dates are the owner's. Each step waits for the one before it.

| Step | What | Who |
|:--|:--|:--|
| Now | make the drafts his own; read r/dotnet's rules | the owner |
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
| [`drafts/reddit-dotnet.md`](drafts/reddit-dotnet.md) | r/dotnet | **new, for the owner's pass** |
| [`drafts/reddit-golang.md`](drafts/reddit-golang.md) | r/golang | **new, for the owner's pass** |
| [`drafts/announcement-long.md`](drafts/announcement-long.md), [`drafts/announcement-short.md`](drafts/announcement-short.md) | the general text of December, approved by the owner, and its short form | from C5 |
| [`drafts/questions.md`](drafts/questions.md) | five hard questions with answers | from C5, for review |
| [`drafts/replies.md`](drafts/replies.md) | answers to every other question that can be expected | brought up to date |
| [`drafts/show-hn.md`](drafts/show-hn.md), [`drafts/short-posts.md`](drafts/short-posts.md) | Hacker News, newsletters | old; written again when their time comes |

## Later

**Hacker News and the newsletters wait.** One thing at a time, and Reddit will show what people trip on. A good moment would be the move to
Go 1.27, which is the next large release.

## Decisions for the owner

1. **The title** of each post; each draft has three.
2. **The points at the end of each draft,** "To look at together".
3. **The day.** r/dotnet first, then r/golang, as in the table above?
