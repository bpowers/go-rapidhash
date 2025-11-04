# go-rapidhash

A faithful port to idiomatic Go of rapidhash

## Commit Message Style

- Initial-line format: component: description
- Component prefix: Use the module/directory name (e.g., llm/gemini, schema, cmd/build/funcschema)
- Description: Start with lowercase, present tense verb, no period
- Length: Keep the initial line concise, typically under 60 characters
- Examples:
  - llm: fix TokenCount() to be cumulative
  - diagram: display equations as LaTeX
  - testing: add basic visual regression tests
- Add 1 to 2 paragraphs of the "why" of the change in the body of the commit message.  Especially highlight any assumptions you made or non-obvious pieces of the change.
- DO NOT use any emoji in the commit message.


## Development Workflow for LLM Agents

It is CRITICAL that you NEVER use the `--no-verify` flag with `git commit`.

When working on this codebase, follow this systematic approach:

### 0. Problem-Solving Philosophy

- **Write high-quality, general-purpose solutions**: Implement solutions that work correctly for all valid inputs, not just test cases. Do not hard-code values or create solutions that only work for specific test inputs.
- **Prioritize the right approach over the first approach**: Research the proper way to implement features rather than implementing workarounds. For example, check if an API provides token usage directly before implementing token counting.
- **Keep implementations simple and maintainable**: Start with the simplest solution that meets requirements. Only add complexity when the simple approach demonstrably fails.
- **No special casing in tests**: Tests should hold all implementations to the same standard. Never add conditional logic in tests that allows certain implementations to skip requirements.
- **Complete all aspects of a task**: When fixing bugs or implementing features, ensure the fix works for all code paths, not just the primary one.  Continue making progress until all aspects of the user's task are done, including newly discovered but necessary work and rework along the way.

### 1. Understanding Requirements
- Read relevant code and documentation (including for libraries via `go doc`) and build a plan based on the user's task.
- ultrathink: if there are important and ambiguous high-level achitecture decisions or "trapdoor" choices, stop and ask the user.
- All implementations must be consistent across providers (OpenAI, Claude, Gemini).
- Start by adding tests to validate assumptions before making changes.
- Use the existing test helpers in `llm/testing/integration.go` as patterns for new test helpers.
- Remember: we want to build the simplest interfaces and abstractions possible while fully addressing the intrinsic complexity of the problem domain.

### 2. Test-First Development
When fixing bugs or adding features: **follow test driven development**, start with reproducing the problem in a failing unit test. only then move on to fixing the problem.
* **Fix implementations** one provider at a time
* **Run gofumpt** after each change: `gofumpt -w <modified files>`
* **Ensure all tests pass** before committing
* **Commit with descriptive messages** strictly following the commit message style from above

### 3. Additional notes
* **Break down into discrete tasks** and track with a todo list
* **Complete each task fully** including tests and formatting before moving to the next
* **Boldly refactor** when needed - there's no legacy code to preserve
* **Address the root cause** if you find that a problem is due to a bad abstraction or deficiency in the current code, stop and create a plan to directly address it.  Do not work around it by skipping tests or leaving part of the user's task unaddressed.  Use the same "Problem-Solving Philosophy", "Understanding Requirements" steps and "Multi-Step Task Execution" approach when this happens - it is much more important that we are systematically improving this codebase than completing tasks as quickly as possible.  


## Development Guide

This section contains important details for how developers and AI agents working on this codebase should structure their code and solutions.

### Go Development Standards

#### Code Style and Safety
- You MUST write concurrency-safe code by default. Favor immutability; use mutexes for shared mutable state.
- Prefer sync.Mutex over sync.RWMutex unless explicitly instructed otherwise: nothing at the lavel of abstraction of this problem domain is perforamnce sensitive enough to need separate read + write locks.
- ALWAYS call Unlock()/RUnlock() in a defer statement, never synchronously
- Remember: Go mutexes are not reentrant.  If you need to call logic that requires holding a lock from callers that both already have the lock held and ones that don't, split the functionality in two: e.g. add a `GetTokens()` method that obtains a lock (and defers the unlock), and then a (non-exported) `getTokensLocked()` method with the actual logic, called both from `GetTokens` and any other package-internal callers who themselves hold the lock.  The function's godoc comment should detail _which_ lock is expected to be held, and `*Locked` variants should NEVER be visible to callers outside the package.  The package's public API should not expose the intricacies of locking to users: it should just work.
- Use `go doc` to inspect and understand third-party APIs before implementing
- Run `gofumpt -w .` before committing to ensure proper formatting
- Use `omitzero` instead of `omitempty` in JSON struct tags


#### Testing
- Use `github.com/stretchr/testify/assert` and `require` for test assertions.
  - Use `require` for fatal errors that should stop the test immediately (like setup failures).
  - Use `assert` for non-fatal assertions that allow the test to continue gathering information.
  - The default error messages are clear enough, avoid adding custom messages to assertions.
- Write table-driven tests with `t.Run()` to test all API variations comprehensively.
- Integration tests should verify both feature availability and actual functionality.


#### Project Conventions
- This is a monorepo with no external package dependencies on it
- When introducing a new abstraction, migrate all users to it and completely remove the old one
- Be bold in refactoring - there's no "legacy code" to preserve
