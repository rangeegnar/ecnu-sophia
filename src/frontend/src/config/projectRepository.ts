// All project-owned links point to the public Sophia repository. Upstream
// attribution and third-party reference documentation are separate.
export const projectRepository = 'https://github.com/rangeegnar/ecnu-sophia'
export const projectCloneUrl = projectRepository + '.git'
export const cliReadmeUrl = projectRepository + '/blob/main/src/cli/README.md'

// Never include raw migration errors, local paths or deployment details in a
// public GitHub URL. A maintainer can add a redacted example before submitting.
export const migrationIssueUrl = projectRepository + '/issues/new?' + new URLSearchParams({
  title: '[Bug] Database migration failed at startup',
}).toString()
