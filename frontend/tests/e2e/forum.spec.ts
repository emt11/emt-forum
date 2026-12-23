import { test, expect, type APIRequestContext, type Page } from '@playwright/test'
import { readFile } from 'node:fs/promises'
import { randomBytes } from 'node:crypto'
import { unzipSync, zipSync, strToU8, strFromU8 } from 'fflate'

const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true })
const unique = () => 'sample_' + randomBytes(5).toString('hex')
const user = async (client: APIRequestContext) => {
  const username = unique()
  const res = await client.post('/api/register', { data: { username, password: unique() } })
  expect(res.ok()).toBeTruthy()
  return (await res.json()).user as { id: number; username: string }
}
const loaded = async (page: Page) => {
  await page.waitForFunction(() => Boolean((document.getElementById('__nuxt') as any)?.__vue_app__))
  await page.evaluate(() => document.fonts.ready)
}
const errors = new Map<Page, string[]>()
test.beforeEach(({ page }) => {
  const log: string[] = []
  errors.set(page, log)
  page.on('pageerror', e => log.push(e.message))
  page.on('console', m => {
    if (/hydration.*mismatch/i.test(m.text())) log.push(m.text().slice(0, 150))
  })
})
test.afterEach(({ page }) => {
  expect(errors.get(page)).toEqual([])
  errors.delete(page)
})

test('illustrated landing page, mobile compact feed, reading controls and SSR', async ({ page }) => {
  await page.goto('/')
  await loaded(page)
  const board = await page.locator('.feed-panel').boundingBox()
  expect(board?.x).toBeCloseTo(128, 0)
  expect(board?.y).toBeCloseTo(437, 0)
  expect(board?.width).toBeCloseTo(900, 0)
  await expect(page.locator('.scene img')).toHaveAttribute('src', '/art/day.webp')
  await button(page, '切换夜间模式').click()
  await expect(page.locator('.scene img')).toHaveAttribute('src', '/art/night.webp')
  await button(page, '背景设置').click()
  await button(page, '放学以后').click()
  await button(page, '应用背景').click()
  await page.reload()
  await expect(page.locator('.scene img')).toHaveAttribute('src', '/art/classroom.webp')
  await page.setViewportSize({ width: 414, height: 896 })
  await button(page, '切换紧凑列表').click()
  await button(page, '最新').click()
  await expect(page.locator('.compact').first()).toBeVisible()
  await expect(page.locator('.dock')).toBeVisible()
  await page.goto('/post/1')
  await loaded(page)
  await expect(page.getByRole('heading', { level: 1 })).toContainText('通关手记')
  await button(page, '阅读设置').click()
  const dialog = page.getByRole('dialog')
  await dialog.getByRole('button', { name: '暖纸' }).click()
  await dialog.getByRole('button', { name: '增大字号' }).click()
  await dialog.getByRole('button', { name: '关闭' }).click()
  await expect(page.locator('html')).toHaveAttribute('data-paper', 'cream')
  await page.locator('.spoiler summary').click()
  await expect(page.locator('.spoiler-body')).toBeVisible()
  await page.setViewportSize({ width: 1536, height: 1060 })
  await expect(page.locator('.prose')).toHaveCSS('font-size', '19.4px')
  await button(page, '专注阅读').click()
  await expect(page.locator('.left-rail')).toHaveCount(0)
  await page.keyboard.press('Escape')
  await expect(page.locator('.left-rail')).toBeVisible()
})

test('visitor sample editor is usable, recoverable and downloadable without an account', async ({ page }) => {
  await page.goto('/editor?template=ue5')
  const editor = page.locator('.cm-content')
  await expect(editor).toContainText('images/alley.webp')
  await editor.click()
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText('\n\n## 本机草稿\n\n中文内容')
  await expect(page.locator('.live-preview')).toContainText('中文内容')
  await expect(page.locator('.save-state')).toContainText('已保存到本机')
  await page.reload()
  await expect(editor).toContainText('中文内容')
  await button(page, '下载 MD + 图片').click()
  const downloaded = page.waitForEvent('download')
  await page.getByRole('menuitem', { name: 'MD + 图片（ZIP）' }).click()
  const zip = unzipSync(await readFile(await (await downloaded).path()))
  expect(Buffer.from(zip['images/alley.webp']!)).toEqual(await readFile('public/art/alley.webp'))
  expect(strFromU8(zip[Object.keys(zip).find(s => s.endsWith('.md'))!]!)).toContain('中文内容')
})

test('registration, live Markdown, upload, autosave, history, publication and discussion', async ({
  page,
}) => {
  const name = unique()
  await page.goto('/')
  await loaded(page)
  await button(page, '登录或注册').click()
  await page.getByRole('menuitem', { name: '注册账号' }).click()
  await page.locator('input[autocomplete=username]').fill(name)
  await page.locator('input[type=password]').fill(unique())
  await button(page, '注册').click()
  await expect(page.locator('.recovery code')).toHaveText(/^[\da-f]{32}$/)
  await button(page, '已妥善保存').click()
  await page.getByRole('link', { name: '写文章', exact: true }).first().click()
  await page.getByLabel('文章标题').fill('游玩记录 ' + name)
  const source = page.locator('.cm-content')
  await source.click()
  await page.keyboard.insertText('## 海边\n\n这一段需要插图。\n\n')
  await page.locator('input[type=file]').first().setInputFiles('public/art/desk.webp')
  await expect(page.locator('.attached')).toContainText('已上传')
  await expect(source).toContainText('images/desk.webp')
  await page.waitForURL('**/editor?id=*')
  await expect(page.locator('.save-state')).toContainText('已自动保存')
  await page.reload()
  await expect(source).toContainText('海边')
  await source.click()
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText('\n\n## 下一站')
  await page.keyboard.press('Control+s')
  await expect(page.locator('.live-preview')).toContainText('下一站')
  await button(page, '历史版本').click()
  await expect(page.getByRole('dialog')).toContainText('版本 1')
  await page
    .getByRole('button', { name: /版本 1 / })
    .first()
    .click()
  await expect(page.locator('.sample')).toContainText('这一段需要插图')
  await button(page, '关闭').click()
  await button(page, '发布').click()
  await button(page, '添加游戏记录与评分').click()
  await page.getByPlaceholder('游戏名称').fill('海风小站')
  await page.getByLabel('综合').fill('8.5')
  await button(page, '确认发布').click()
  await page.waitForURL('**/post/*')
  await expect(page.locator('.game-card')).toContainText('8.5')
  await expect
    .poll(() => page.locator('.prose img').evaluate((img: HTMLImageElement) => img.naturalWidth))
    .toBeGreaterThan(0)
  await button(page, '点赞').click()
  await expect(button(page, '取消点赞')).toBeVisible()
  await button(page, '收藏').click()
  await expect(button(page, '取消收藏')).toBeVisible()
  await page.getByLabel('评论内容').fill('一楼评论')
  await button(page, '发送').click()
  await expect(page.locator('.comment-body')).toHaveText('一楼评论')
  await button(page, '回复').click()
  await page.getByLabel('评论内容').fill('楼中楼')
  await button(page, '发送').click()
  await expect(page.getByRole('dialog').locator('.nested')).toContainText('楼中楼')
  await button(page, '关闭').click()
  const link = page.url()
  for (const scope of ['mygames', 'history', 'bookmarks', 'mine']) {
    await page.goto('/library?scope=' + scope)
    await expect(page.locator('.entry-title').first()).toContainText(name)
  }
  await page.goto(link)
  await loaded(page)
  await button(page, '更多操作').click()
  await page.getByRole('menuitem', { name: '编辑文章' }).click()
  await expect(source).toContainText('下一站')
  await source.click()
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText('编辑中的内容')
  await expect(page.locator('.save-state')).toContainText('未发布')
  const server = await page.request.get('/api/posts/' + link.split('/').pop())
  expect((await server.json()).content).not.toContain('编辑中的内容')
})

test('ZIP import, nested Chinese filenames, named readers and revocation', async ({
  page,
  browser,
  baseURL,
}) => {
  await user(page.request)
  const reader = await browser.newContext({ baseURL })
  const person = await user(reader.request)
  const photo = await readFile('public/art/ride.webp')
  const text = '## 夜车\n\n![电车](图片/沿海%20列车.webp)\n\n最后一班车。'
  const input = zipSync({ '日记/夜车.md': strToU8(text), '日记/图片/沿海 列车.webp': photo })
  try {
    await page.goto('/editor?import=1')
    const form = page.getByRole('dialog')
    await form
      .locator('input[type=file]')
      .setInputFiles({ name: '夜车.zip', mimeType: 'application/zip', buffer: Buffer.from(input) })
    await form.getByRole('button', { name: '导入文档', exact: true }).click()
    await expect(page.locator('.attached')).toContainText('沿海 列车.webp')
    await expect(page.locator('.live-preview img')).toBeVisible()
    await button(page, '发布').click()
    await button(page, '指定读者').click()
    await form.getByLabel('读者用户名').fill(person.username)
    await button(page, '保存并分享').click()
    await page.waitForURL('**/post/*')
    const id = page.url().split('/').pop()!
    const route = '/api/posts/' + id
    const before = await reader.request.get(route)
    expect(before.ok()).toBeTruthy()
    const body = await before.json()
    expect(body.content).toEqual(text)
    expect(body.readers).toBeFalsy()
    const path = '/api/media/' + body.attachments[0].id
    expect((await reader.request.get(path)).ok()).toBeTruthy()
    const offline = unzipSync(await (await reader.request.get(route + '/download')).body())
    expect(Buffer.from(offline['图片/沿海 列车.webp']!)).toEqual(photo)
    expect(strFromU8(offline['夜车.md']!)).toEqual(text)
    const second = await reader.newPage()
    await second.goto('/library?scope=inbox')
    await expect(second.locator('.entry-title')).toHaveText('夜车')
    await second.goto('/notifications')
    await expect(second.locator('.message')).toContainText('分享')
    await page.goto('/editor?id=' + id)
    await button(page, '更新').click()
    await form.getByRole('button', { name: '仅自己可见' }).click()
    await button(page, '保存为私密').click()
    await page.waitForURL('**/post/' + id)
    expect((await reader.request.get(route)).status()).toEqual(404)
    expect((await reader.request.get(path)).status()).toEqual(404)
    expect((await reader.request.get(route + '/download')).status()).toEqual(404)
  } finally {
    await reader.close()
  }
})

test('background image, transcoded loop, pause and persisted settings', async ({ page }) => {
  await user(page.request)
  await page.goto('/')
  await loaded(page)
  await button(page, '背景设置').click()
  const dialog = page.getByRole('dialog')
  await button(page, '静态图片').click()
  await dialog.locator('input[type=file]').setInputFiles('public/art/desk.webp')
  await expect(dialog.locator('.choice.active')).toContainText('desk.webp')
  await button(page, '应用背景').click()
  await expect(page.locator('.scene img')).toHaveAttribute('src', /^\/api\/media\//)
  await page.reload()
  await expect(page.locator('.scene img')).toHaveAttribute('src', /^\/api\/media\//)
  if (!process.env.EMT_E2E_VIDEO) return
  await button(page, '背景设置').click()
  await button(page, '动态背景').click()
  await dialog.locator('input[type=file]').setInputFiles(process.env.EMT_E2E_VIDEO)
  const movie = dialog.getByRole('button', { name: 'sky.mp4', exact: true })
  await expect(movie).toBeEnabled({ timeout: 25000 })
  await movie.click()
  await button(page, '应用背景').click()
  const video = page.locator('.scene video')
  await expect(video).toBeVisible()
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.readyState)).toBeGreaterThan(1)
  await button(page, '暂停背景').click()
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.paused)).toBe(true)
  await button(page, '播放背景').click()
  await expect.poll(() => video.evaluate((v: HTMLVideoElement) => v.paused)).toBe(false)
})

test('editor safely renders code, diagrams, math and spoilers', async ({ page }) => {
  await page.goto('/editor')
  await page.locator('.cm-content').click()
  await page.keyboard.insertText(
    '## 笔记\n\n$x^2$\n\n```go\npackage main\n```\n\n```mermaid\nflowchart LR\n A[开始]-->B[完成]\n```\n\n:::spoiler 结局\n好结局\n:::\n\n<script>throw new Error("no")</script>',
  )
  await expect(page.locator('.katex')).toHaveCount(1)
  await expect(page.locator('.shiki')).toHaveCount(1)
  await expect(page.locator('.diagram')).toHaveCount(1)
  await expect(page.locator('.spoiler')).toHaveCount(1)
  await expect(page.locator('.live-preview script')).toHaveCount(0)
  expect(
    await page.locator('img.diagram').evaluate((el: HTMLImageElement) => el.naturalWidth),
  ).toBeGreaterThan(0)
})

test('separate Markdown and images, a repaired reference and a portable export', async ({ page }) => {
  await user(page.request)
  const main = '![小巷](images/alley.webp)\n\n![书桌](images/desk.webp)'
  await page.goto('/editor?import=1')
  const dialog = page.getByRole('dialog')
  await dialog.locator('input[type=file]').setInputFiles([
    { name: '散步.md', mimeType: 'text/markdown', buffer: Buffer.from(main) },
    { name: 'alley.webp', mimeType: 'image/webp', buffer: await readFile('public/art/alley.webp') },
  ])
  await dialog.getByRole('button', { name: '导入文档', exact: true }).click()
  await expect(page.locator('.tray-files')).toContainText('缺少 images/desk.webp')
  await page.locator('main input[type=file]').setInputFiles('public/art/desk.webp')
  await expect(page.locator('.tray-files')).not.toContainText('缺少')
  await expect(page.locator('.live-preview img')).toHaveCount(2)
  await button(page, '下载 MD + 图片').click()
  const event = page.waitForEvent('download')
  await page.getByRole('menuitem', { name: 'MD + 图片（ZIP）' }).click()
  const files = unzipSync(await readFile(await (await event).path()))
  expect(strFromU8(files['散步.md']!)).toBe(main)
  for (const name of ['desk', 'alley']) {
    expect(Buffer.from(files['images/' + name + '.webp']!)).toEqual(
      await readFile('public/art/' + name + '.webp'),
    )
  }
})

test('immediate navigation saves a first draft, simultaneous edits remain recoverable', async ({
  page,
  context,
}) => {
  await user(page.request)
  const title = '尚未自动保存 ' + unique()
  await page.goto('/editor')
  await page.getByLabel('文章标题').fill(title)
  await page.getByRole('link', { name: '返回论坛' }).click()
  await page.waitForURL(url => url.pathname === '/')
  const drafts = await (await page.request.get('/api/posts?scope=drafts')).json()
  expect(drafts.total).toBe(1)
  expect(drafts.items[0].title).toBe(title)
  const id = drafts.items[0].id
  const second = await context.newPage()
  try {
    for (const tab of [page, second]) {
      await tab.goto('/editor?id=' + id)
      await expect(tab.getByLabel('文章标题')).toHaveValue(title)
    }
    await page.getByLabel('文章标题').fill(title + '第一份')
    await page.keyboard.press('Control+s')
    await expect
      .poll(async () => (await (await page.request.get('/api/posts/' + id)).json()).title)
      .toBe(title + '第一份')
    await second.getByLabel('文章标题').fill(title + '第二份')
    await second.keyboard.press('Control+s')
    await expect(second.locator('.warning')).toContainText('已有更新的版本')
    await second.reload()
    await expect(second.getByRole('dialog')).toContainText('第二份')
    await button(second, '使用服务器版本').click()
    await expect(second.getByLabel('文章标题')).toHaveValue(title + '第一份')
  } finally {
    await second.close()
  }
})

test('a new login in another tab cannot take ownership of the current draft', async ({ page }) => {
  const owner = await user(page.request)
  await page.goto('/editor')
  await expect(page.locator('.cm-content')).toBeVisible()
  const other = await user(page.request)
  expect(other.id).not.toBe(owner.id)
  await page.getByLabel('文章标题').fill('保留在原账号下')
  const response = page.waitForResponse(
    res => res.url().endsWith('/api/posts') && res.request().method() === 'POST',
  )
  await page.keyboard.press('Control+s')
  expect((await response).status()).toBe(412)
  await expect(page.locator('.warning')).toContainText('账号已切换')
  expect(await page.evaluate(id => localStorage.getItem('emt:' + id + ':new'), owner.id)).toContain(
    '保留在原账号下',
  )
  const drafts = await (await page.request.get('/api/posts?scope=drafts')).json()
  expect(drafts.total).toBe(0)
})

test('search, follow, unfollow, categories and image filters', async ({ page }) => {
  await user(page.request)
  await page.goto('/')
  await loaded(page)
  await page.keyboard.press('/')
  await page.getByRole('dialog').getByLabel('搜索内容').fill('潮汐来信')
  await button(page, '搜索').click()
  await page.locator('.entry-title').filter({ hasText: '通关手记' }).first().click()
  await button(page, '关注').click()
  await expect(button(page, '已关注')).toBeVisible()
  await page.goto('/following')
  await expect(page.locator('.feed')).toContainText('潮汐来信')
  await button(page, '关注列表').click()
  await expect(page.locator('.people')).toContainText('青叶')
  await button(page, '取消关注').click()
  await expect(page.locator('.people')).toContainText('还没有关注任何人')
  await page.goto('/categories')
  await page
    .getByRole('link', { name: /学习笔记/ })
    .first()
    .click()
  await expect(page.locator('.feed')).toContainText('雨后石板路')
  await button(page, '筛选').click()
  await page.getByLabel('只看含图片的帖子').check()
  await button(page, '应用筛选').click()
  await expect(page.locator('.filter-info')).toBeVisible()
  await expect(page.locator('.feed')).toContainText('雨后石板路')
})

test('mobile editing handles pasted and dropped images and restores the saved preview', async ({ page }) => {
  await user(page.request)
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/editor')
  const cm = page.locator('.cm-content')
  await cm.click()
  await page.getByLabel('文章标题').fill('通勤途中')
  await cm.click()
  await page.keyboard.insertText('## 沿海车站\n\n')
  for (const [event, name] of [
    ['paste', 'alley'],
    ['drop', 'desk'],
  ] as const) {
    await cm.evaluate(
      async (target, { event, name }) => {
        const blob = await (await fetch('/art/' + name + '.webp')).blob()
        const transfer = new DataTransfer()
        transfer.items.add(new File([blob], name + '.webp', { type: 'image/webp' }))
        const rect = target.getBoundingClientRect()
        if (event === 'paste') {
          target.dispatchEvent(
            new ClipboardEvent('paste', { bubbles: true, cancelable: true, clipboardData: transfer }),
          )
        } else {
          target.dispatchEvent(
            new DragEvent('drop', {
              bubbles: true,
              cancelable: true,
              dataTransfer: transfer,
              clientX: rect.left + 8,
              clientY: rect.top + 10,
            }),
          )
        }
      },
      { event, name },
    )
    await expect(cm).toContainText(name + '.webp')
  }
  await button(page, '预览').click()
  await expect(page.locator('.live-preview img')).toHaveCount(2)
  await page.waitForURL('**/editor?id=*')
  await expect(page.locator('.save-state')).toContainText('已自动保存')
  await page.reload()
  await expect(cm).toContainText('沿海车站')
  await button(page, '预览').click()
  await expect(page.locator('.live-preview img')).toHaveCount(2)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390)
})

test('the recovery dialog rotates the personal recovery code and restores account access', async ({
  page,
  browser,
  baseURL,
}) => {
  const username = unique()
  const prior = await browser.newContext({ baseURL })
  try {
    const signup = await prior.request.post('/api/register', { data: { username, password: unique() } })
    expect(signup.ok()).toBe(true)
    const original = await signup.json()
    await page.goto('/')
    await loaded(page)
    await button(page, '登录或注册').click()
    await page.getByRole('menuitem', { name: '登录', exact: true }).click()
    await button(page, '忘记密码').click()
    await page.locator('input[autocomplete=username]').fill(username)
    await page.getByPlaceholder('上次保存的恢复码').fill(original.recoveryCode)
    await page.getByLabel('新密码').fill(unique())
    await button(page, '找回密码').click()
    const code = page.locator('.recovery code')
    await expect(code).toHaveText(/^[\da-f]{32}$/)
    expect(await code.innerText()).not.toBe(original.recoveryCode)
    await button(page, '已妥善保存').click()
    await expect(button(page, '个人菜单')).toBeVisible()
    expect((await (await page.request.get('/api/me')).json()).user.id).toEqual(original.user.id)
    expect((await (await prior.request.get('/api/me')).json()).user).toBeNull()
  } finally {
    await prior.close()
  }
})

test('reader resizes, remembers the width, folds outline branches and handles phones', async ({ page }) => {
  await user(page.request)
  const res = await page.request.post('/api/posts', {
    data: {
      category: 'notes',
      title: unique(),
      content:
        '## 光栅化与着色\n\n### 采样\n\n#### 抗锯齿\n\n正文\n\n### 纹理映射\n\n## 几何、光线追踪与材质\n\n正文',
      status: 'public',
    },
  })
  const id = (await res.json()).id
  await page.goto('/post/' + id)
  await loaded(page)
  const rail = page.locator('.left-rail')
  const grip = page.locator('.divider .grip')
  const slider = page.getByRole('separator', { name: '调整目录宽度' })
  await expect(rail).toHaveCSS('width', '276px')
  const rect = (await grip.boundingBox())!
  const x = rect.x + rect.width / 2,
    y = rect.y + rect.height / 2
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + 84, y, { steps: 8 })
  const saved = page.waitForResponse(r => r.url().endsWith('/api/me/settings') && r.ok())
  await page.mouse.up()
  await saved
  await expect(slider).toHaveAttribute('aria-valuenow', '360')
  await page.reload()
  await loaded(page)
  await expect(rail).toHaveCSS('width', '360px')
  await slider.press('ArrowLeft')
  await expect(rail).toHaveCSS('width', '348px')
  await slider.press('End')
  await expect(rail).toHaveCSS('width', '480px')
  await grip.dblclick()
  await expect(rail).toHaveCSS('width', '276px')
  const nav = page.getByRole('navigation', { name: '文章章节' })
  await button(page, '折叠 采样').click()
  await expect(nav.getByText('抗锯齿')).toHaveCount(0)
  await expect(nav.getByText('纹理映射')).toBeVisible()
  await button(page, '折叠 光栅化与着色').click()
  await expect(nav.locator('.jump')).toHaveCount(2)
  await button(page, '全部展开').click()
  await expect(nav.locator('.jump')).toHaveCount(5)
  await button(page, '全部折叠').click()
  await expect(nav.locator('.jump')).toHaveCount(2)
  await page.setViewportSize({ width: 390, height: 844 })
  await expect(rail).toBeHidden()
  await button(page, '文章目录').click()
  await button(page, '折叠 光栅化与着色').click()
  await expect(nav.locator('.jump')).toHaveCount(2)
  await button(page, '几何、光线追踪与材质').click()
  await expect(page.getByRole('dialog')).toHaveCount(0)
})
test('topic path and spaced tags can be published, searched, intersected and edited', async ({ page }) => {
  await user(page.request)
  const name = unique(),
    course = 'GAMES101-' + name
  await page.goto('/editor')
  await loaded(page)
  await page.getByLabel('文章标题').fill(name)
  await page.locator('.cm-content').click()
  await page.keyboard.insertText('图形学笔记')
  await button(page, '发布').click()
  await page.getByLabel('一级分类').fill('计算机图形学')
  await page.getByLabel('二级分类').fill(course)
  await page.getByLabel('三级分类').fill('光栅化')
  const tag = page.getByRole('textbox', { name: '标签', exact: true })
  await tag.fill('游戏 AI')
  await tag.press('Enter')
  await button(page, '移除标签 游戏 AI').waitFor()
  await tag.fill('纹理，光栅化')
  await button(page, '确认发布').click()
  await page.waitForURL('**/post/*')
  const url = page.url()
  await expect(page.locator('.article-tags a')).toHaveText(['#游戏 AI', '#纹理', '#光栅化'])
  await page.locator('.trail a').filter({ hasText: course }).click()
  await expect(page.locator('.selection')).toContainText(course)
  await expect(page.locator('.entry-title')).toHaveCount(1)
  await page.locator('.cloud a').filter({ hasText: '游戏 AI' }).click()
  await expect(page.locator('.selected-tag')).toContainText('游戏 AI')
  await expect(page.locator('.entry-title')).toHaveText(name)
  await page.locator('.node a').filter({ hasText: '光栅化' }).click()
  await expect(page.locator('.selection nav')).toContainText('光栅化')
  await page.getByLabel('清除标签').click()
  await expect(page.locator('.selected-tag')).toHaveCount(0)
  await page.goto(url)
  await page.locator('.article-tags a').first().click()
  await expect(page.locator('.selected-tag')).toContainText('#游戏 AI')
  await expect(page.locator('.entry-title').filter({ hasText: name })).toHaveCount(1)
  await page.goto('/editor?id=' + url.split('/').pop())
  await loaded(page)
  await expect(page.getByLabel('文章标题')).toHaveValue(name)
  await button(page, '更新').click()
  await expect(page.getByLabel('二级分类')).toHaveValue(course)
  await button(page, '移除标签 纹理').click()
  await page.getByLabel('三级分类').fill('着色')
  await button(page, '确认更新').click()
  await page.waitForURL('**/post/*')
  await expect(page.locator('.trail')).toContainText('着色')
  await expect(page.locator('.article-tags a')).toHaveText(['#游戏 AI', '#光栅化'])
})

test('the mobile catalog folds, combines tag and image filters and supports back navigation', async ({
  page,
}) => {
  await user(page.request)
  const course = unique()
  const root = '引擎/' + course
  const tag = '图形 ' + unique()
  for (const chapter of ['渲染', '光照']) {
    const res = await page.request.post('/api/posts', {
      data: {
        category: 'notes',
        title: course + chapter,
        topicPath: root + '/' + chapter,
        tags: [chapter, tag],
        content: '## 内容\n\n笔记',
        status: 'public',
      },
    })
    expect(res.ok()).toBeTruthy()
  }
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/categories/notes?topicPath=' + encodeURIComponent(root))
  await loaded(page)
  await expect(page.locator('.entry-title')).toHaveCount(2)
  const tree = page.getByRole('navigation', { name: '分级目录' })
  await button(page, '分类与标签').click()
  await button(page, '折叠 ' + course).click()
  await expect(tree.getByText('光照', { exact: true })).toHaveCount(0)
  await button(page, '展开 ' + course).click()
  await tree.getByText('光照', { exact: true }).click()
  await expect(tree).toBeHidden()
  await expect(page.locator('.entry-title')).toHaveText(course + '光照')
  await page.goBack()
  await expect(page.locator('.entry-title')).toHaveCount(2)
  await button(page, '筛选').click()
  await page
    .getByRole('dialog')
    .getByLabel('标签')
    .fill('#' + tag)
  await button(page, '应用筛选').click()
  await expect(page.locator('.selected-tag')).toContainText(tag)
  await button(page, '筛选').click()
  await page.getByLabel('只看含图片的帖子').check()
  await button(page, '应用筛选').click()
  await expect(page.locator('.filter-info')).toContainText('0 篇')
  await button(page, '分类与标签').click()
  await expect(page.locator('.catalog')).toContainText('当前条件下没有分类或标签')
  await button(page, '清除筛选').click()
  await expect(tree.getByText('光照', { exact: true })).toBeVisible()
  await expect(page.locator('.entry-title')).toHaveCount(2)
  await page.getByLabel('清除标签').click()
  await expect(page.locator('.selected-tag')).toHaveCount(0)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390)
})

test('course outline groups link straight to other notes on desktop and mobile', async ({ page }) => {
  await user(page.request)
  const create = async (title: string, content: string) => {
    const res = await page.request.post('/api/posts', {
      data: { title, content, category: 'notes', status: 'public' },
    })
    expect(res.ok()).toBeTruthy()
    return (await res.json()).id as number
  }
  const chapter = await create(unique(), '## 内容\n\n笔记')
  const index = await create(
    unique(),
    '## 光栅化与着色\n\n- [04　光栅化](/post/' + chapter + ')\n\n## 参考\n\n- [外部](https://example.org/)',
  )
  const nav = page.getByRole('navigation', { name: '文章章节' })
  const entry = nav.getByRole('link', { name: '04　光栅化' })
  await page.goto('/post/' + index)
  await loaded(page)
  await expect(nav.getByRole('link')).toHaveCount(0)
  await button(page, '展开 光栅化与着色').click()
  await expect(entry).toHaveAttribute('href', '/post/' + chapter)
  await expect(nav.getByRole('link')).toHaveCount(1)
  await button(page, '全部折叠').click()
  await expect(entry).toHaveCount(0)
  await page.setViewportSize({ width: 390, height: 844 })
  await button(page, '文章目录').click()
  await button(page, '全部展开').click()
  await entry.click()
  await page.waitForURL('**/post/' + chapter)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(nav).toBeHidden()
  await expect(page.locator('.paper-content h2')).toHaveText('内容')
})
