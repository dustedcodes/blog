<!--
    Tags: oss ai github security
    Description: In the age of AI, writing code is cheap while reviewing PRs is expensive. Why open source should close pull requests and let users donate tokens instead.
    Image.URL: https://cdn.dusted.codes/images/blog-posts/2026-12-20/banner.jpg
    Image.Width: 1344
    Image.Height: 756
    Image.Size: 693404
    Image.MimeType: image/jpeg
-->

# Pull the plug on pull requests, tip the tokens

![Pull the plug on pull requests, tip the tokens](https://cdn.dusted.codes/images/blog-posts/2026-12-20/banner.jpg)

For the last fifteen years, getting a pull request from a complete stranger felt like one of the quiet miracles of open source. Someone out there used your library, ran into a bug, took the time to understand your codebase, and sent a fix back with a polite note.

That era is coming to an end.

Not because people stopped caring about open source, and not just because the internet has bad actors. It's because the basic economics of writing code have shifted overnight.

For a long time, the sheer effort required to put together a decent pull request acted as a natural spam filter. Nobody accidentally spent a Saturday afternoon cloning your repository, figuring out your conventions, and getting the tests to pass unless they genuinely cared about the problem. AI removed that filter. Anyone can now point an agent at an open issue, wait thirty seconds, and hand a maintainer a neatly formatted 400-line pull request.

Writing code is cheap now. Reviewing it, checking subtle invariants, guarding security boundaries, and maintaining it for the next five years is still expensive.

## The mystery-model problem

Most maintainers have already felt the first wave of this: drive-by refactors nobody asked for, speculative features from people who don't actually use the project, and confident security reports describing bugs that don't exist. From a security perspective, that noise is genuinely dangerous. Review fatigue is real, and a tired maintainer skimming plausible-looking diffs is far more likely to miss a subtle flaw or a deliberate backdoor.

Interestingly, the obvious slop isn't even the hardest part. You can spot a broken PR and close it in ten seconds.

The real time sink is the *plausible* pull request. Everything compiles, the linter is happy, CI is a wall of reassuring green checkmarks, and the contributor is genuinely trying to help.

Yet as a maintainer, you still have no idea **which LLM** produced that code, what context it was given, or whether the author really understood the diff themselves. Passing CI is a low bar. A less capable model can happily satisfy every existing test while leaving behind awkward abstractions and subtle edge cases that a stronger frontier model would have handled much more cleanly.

At that point, even a well-intentioned PR feels less like help and more like homework. You know your codebase inside out. You have your own architectural taste, your own conventions, and your own preferred model and tooling. Increasingly, it's both faster and yields noticeably better code to implement a fix yourself than to spend an evening diplomatically steering a stranger through cleaning up whatever their mystery model generated.

Writing code isn't the bottleneck anymore. Engineering judgement is.

## Open source without open pull requests

Whenever this comes up, the natural reaction is to wonder whether closing pull requests undermines the whole point of open source.

I don't think it does. We just tend to lump **open source** and **open contribution** into the same bucket. The enduring value of open source was never letting strangers drop arbitrary diffs into a maintainer's review queue. Its real value is public, auditable code, shared infrastructure, freedom from vendor lock-in, and the ability to inspect, self-host, or fork software whenever you need to. In a world rapidly filling up with proprietary AI black boxes, that matters more than ever.

SQLite has operated as "open source, not open contribution" for decades, and it's doing just fine. In the age of AI, disabling public pull requests by default shouldn't be seen as hostile or closed-minded. It's simply sensible hygiene.

Keep the issue tracker open and welcoming. Good bug reports, minimal reproductions, and thoughtful discussions are still hugely valuable. We just don't need to pretend that an unsolicited diff from a stranger is still the best way to turn an issue into merged code.

## A better contribution: donate tokens

If you rely on an open source project and want to help fix a bug or move a feature forward, there is a much more practical way to contribute today: **donate tokens instead of a pull request.**

Think about how backwards the current loop is. A contributor spends their own tokens running whichever model they happen to have on a codebase they barely know, produces a diff of uncertain quality, and then asks an unpaid maintainer to spend their evening reviewing and polishing it. Both sides burn effort, and the codebase rarely gets the best possible result.

Now flip that around. Imagine if platforms like GitHub, GitLab, or the major AI providers let users contribute inference credits directly to a repository's token pool. Rather than opening an unsolicited pull request, you open a clear issue describing the problem and chip some tokens into the project's pot.

The maintainer can then put those tokens to work with *their* chosen frontier model, *their* repo instructions and tooling, and years of intuition about how the project fits together.

Everything lines up much more cleanly. The codebase keeps a single coherent vision instead of becoming a patchwork stitched together by a dozen different models. Maintainers spend their time on design and verification rather than endless PR triage, and stop paying out of pocket for API bills on free software. And users who want to support a tool they depend on don't have to spend a weekend learning its internals just to be helpful.

## Two ground rules

For token donations to work, two boundaries need to be clear from the start.

First, **they have to come with no strings attached.** As I wrote previously in [Fund OSS through package managers](/fund-oss-through-package-managers), financial support in open source can turn sour quickly if donors feel their contribution buys them special treatment. A token pool should fund the project as a whole, never operate like a vending machine where inserting credits lets you order a feature off a menu. Even with plenty of tokens, maintainer attention remains the scarcest resource.

Second, **great bug reports are still irreplaceable.** You could hand a maintainer a mountain of tokens and the best model available, and it still won't reproduce an obscure bug that only shows up behind your corporate proxy or on an unusual ARM box sitting under your desk. Clear reproductions, logs, and volunteering to test a candidate fix will always be gold.

## Updating the workflow

The pull request was a great invention for a world where writing code was slow and scarce. That simply isn't the bottleneck anymore.

Disallowing public pull requests doesn't mean turning our backs on open source. It means letting the workflow catch up with reality: keep the code open, keep the issue tracker friendly, and let the people who maintain the project write the code with the best tools they have.

Next time you want to help an open source project out, leave the AI-generated pull request in draft. Open a crisp issue instead, and let's push our platforms to give us an easy way to send the maintainer the tokens to build it properly.

GitHub, GitLab, and the AI labs, the ball is in your court!
