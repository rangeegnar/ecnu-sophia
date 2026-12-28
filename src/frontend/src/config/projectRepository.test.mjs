import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { cliReadmeUrl, migrationIssueUrl, projectCloneUrl, projectRepository } from './projectRepository.ts'

const source = path => readFileSync(new URL('../' + path, import.meta.url), 'utf8')

test('Sophia clone and CLI documentation use the nested project layout', () => {
  assert.equal(projectRepository, 'https://github.com/rangeegnar/ecnu-sophia')
  assert.equal(projectCloneUrl, projectRepository + '.git')
  assert.equal(cliReadmeUrl, projectRepository + '/blob/main/src/cli/README.md')
  const cli = source('views/integrations/CliIntegrationLanding.vue')
  assert.match(cli, /cd ecnu-sophia\/src\/cli/)
  assert.match(cli, /window\.open\(cliReadmeUrl,/)
})

test('the public issue URL contains no diagnostics or private deployment data', () => {
  const issue = new URL(migrationIssueUrl)
  assert.equal(issue.origin + issue.pathname, projectRepository + '/issues/new')
  assert.deepEqual([...issue.searchParams.keys()], ['title'])
  assert.match(source('views/settings/SystemInfo.vue'), /:href="migrationIssueUrl"/)
})

test('both login links and the user menu point to the same repository', () => {
  const login = source('views/auth/Login.vue')
  assert.equal(login.match(/:href="projectRepository"/g)?.length, 2)
  assert.match(source('components/UserMenu.vue'), /:href="projectRepository"/)
})

test('all languages provide four distinct, keyboard-selectable reading prompts', async () => {
  const cover = source('views/auth/ReadingCover.vue')
  assert.match(cover, /<button\s+v-for=/)
  assert.match(cover, /:aria-pressed=/)
  assert.match(cover, /aria-live="polite"/)
  for (const locale of ['zh-CN', 'zh-TW', 'en-US', 'ja-JP', 'ko-KR', 'ru-RU']) {
    const { default: { platform } } = await import('../i18n/locales/' + locale + '/common.ts')
    assert.ok(platform.discipline, locale)
    assert.equal(platform.readings.length, 4, locale)
    for (const field of ['label', 'question']) {
      assert.equal(new Set(platform.readings.map(item => item[field].trim()).filter(Boolean)).size, 4, locale)
    }
  }
})
