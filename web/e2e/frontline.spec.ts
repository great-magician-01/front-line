import { test, expect, type APIRequestContext, type Page } from '@playwright/test'

const baseDate = process.env.E2E_EDITION_DATE || '2026-12-26'
const targetDate = process.env.E2E_TARGET_DATE || '2026-12-27'
const artifactsDir = process.env.E2E_ARTIFACTS_DIR || ''
const username = process.env.E2E_USERNAME || 'admin'
const password = process.env.E2E_PASSWORD || ''
const internalToken = process.env.E2E_INTERNAL_TOKEN || ''

function assertEnv(): void {
  test.skip(!password || !internalToken, 'Set E2E_PASSWORD and E2E_INTERNAL_TOKEN to run browser E2E tests')
}

async function shot(page: Page, name: string): Promise<void> {
  if (!artifactsDir) return
  await page.screenshot({ path: artifactsDir + '/' + name + '.png', fullPage: false })
}

function fixtureEdition(generationId: string) {
  const detailOne = [
    '过去一段时间，模型能力展示往往围绕单项基准成绩展开。近期几份技术报告却出现了相似转向：它们把网页检索、代码执行和多步任务规划放进同一个工作流程。',
    '',
    '其中一个明显变化是，模型不再只是决定调用哪个工具，还开始决定何时停止调用、如何验证中间结果，以及何时回到原始问题重新规划。',
    '',
    '## 为什么这次变化值得关注',
    '',
    '工具调用本身并不新鲜，真正的差异在于**失败恢复**。早期流程通常在工具返回异常后结束任务；新的实现会保留已经完成的部分，重新选择搜索词或调整执行顺序。',
    '',
    '> 评价一个 Agent 的标准，不只是它成功时做得多好，也包括它在失败之后能否找回上下文。',
    '',
    '## 仍然需要谨慎看待的部分',
    '',
    '- 不同项目使用的任务集并不完全一致，不能直接比较成功率。',
    '- 更长的推理链意味着更高的 Token 成本与更复杂的审计需求。',
    '',
    '本文只保留来源能够支持的结论，不将演示视频中的表现视为普遍能力。',
  ].join('\n')
  return {
    schema_version: 1,
    generation_id: generationId,
    edition_date: baseDate,
    sections: [
      {
        kind: 'ai',
        status: 'ready',
        brief_markdown:
          '## 模型工具链继续收敛\n\n今天的重点不是单一发布，而是模型、检索与开发工具开始形成更稳定的组合。\n\n- 开源项目把工具调用放进统一推理流程\n- 本地 Agent 工具开始重视断点恢复与审计',
        items: [
          {
            client_item_key: 'ai_e2e_1',
            title: '开源模型进入协同推理阶段，工具调用成为默认能力',
            summary:
              '多个开源项目把搜索、代码执行与任务规划整合进统一推理流程，变化的重点从 benchmark 转向真实任务完成率。',
            detail_markdown: detailOne,
            published_at: new Date(baseDate + 'T08:40:00+08:00').toISOString(),
            event_key: 'event_ai_e2e_1',
            follow_run_id: null,
            importance: 9,
            sort_order: 1,
            sources: [
              {
                source_key: 's1',
                title: '模型官方技术报告',
                url: 'https://example.com/report/cooperative-reasoning',
                site_name: 'Example Research',
                published_at: null,
                provider: 'tavily',
              },
              {
                source_key: 's2',
                title: '开源项目 Release 与架构说明',
                url: 'https://github.com/example/agent-runtime/releases',
                site_name: 'GitHub',
                published_at: null,
                provider: 'deepseek',
              },
            ],
          },
          {
            client_item_key: 'ai_e2e_2',
            title: '本地 Agent 工具开始重视断点恢复与可审计运行记录',
            summary: '新版本集中补齐长任务恢复、工具调用日志与本地数据边界，对私人自动化流程更有意义。',
            detail_markdown:
              '## 断点恢复\n\n长任务中断后，工具可以复用已经完成的部分，而不是从头开始。\n\n## 审计记录\n\n每次工具调用都留下时间、输入摘要与结果状态，方便排查问题。',
            published_at: null,
            event_key: 'event_ai_e2e_2',
            follow_run_id: null,
            importance: 7,
            sort_order: 2,
            sources: [
              {
                source_key: 's1',
                title: '项目 Release 说明',
                url: 'https://example.com/agent/release-notes',
                site_name: 'Example Project',
                published_at: null,
                provider: 'tavily',
              },
            ],
          },
        ],
      },
      {
        kind: 'acg',
        status: 'ready',
        brief_markdown: 'ACG 方面，多部作品公开后续制作计划，独立游戏则集中披露冬季发行安排。',
        items: [
          {
            client_item_key: 'acg_e2e_1',
            title: '《星轨回响》第二季公布制作阵容，首支视觉图同步公开',
            summary: '官方确认核心制作团队回归，播出时间仍未公布；目前仅有制作决定与视觉图。',
            detail_markdown:
              '## 已确认信息\n\n官方公告确认导演与系列构成回归，并公开首支视觉图。\n\n## 尚未确认\n\n播出时间与具体集数仍未公布，请以官方后续公告为准。',
            published_at: null,
            event_key: 'event_acg_e2e_1',
            follow_run_id: null,
            importance: 8,
            sort_order: 1,
            sources: [
              {
                source_key: 's1',
                title: '作品官网公告',
                url: 'https://example.org/starlight-echo/season-2',
                site_name: '作品官网',
                published_at: null,
                provider: 'tavily',
              },
            ],
          },
          {
            client_item_key: 'acg_e2e_2',
            title: '独立游戏冬季发行安排集中公开',
            summary: '多款独立游戏公布试玩版与正式发行窗口，部分作品确认加入中文支持。',
            detail_markdown: '多家独立团队公布了冬季发行计划，试玩版将陆续上线。',
            published_at: null,
            event_key: 'event_acg_e2e_2',
            follow_run_id: null,
            importance: 5,
            sort_order: 2,
            sources: [
              {
                source_key: 's1',
                title: '发行商冬季活动页面',
                url: 'https://example.org/indie-winter',
                site_name: 'Indie Press',
                published_at: null,
                provider: 'deepseek',
              },
            ],
          },
        ],
      },
    ],
  }
}

async function internalPost(request: APIRequestContext, path: string, data: unknown) {
  return request.post(path, {
    headers: { Authorization: 'Bearer ' + internalToken, 'X-Request-Id': 'e2e-' + Date.now() },
    data,
  })
}

async function seedBaseEdition(request: APIRequestContext): Promise<string> {
  const generationId = 'e2e-' + Date.now() + '-base'
  const upload = await internalPost(request, '/api/internal/v1/editions/upload', fixtureEdition(generationId))
  expect(upload.status(), await upload.text()).toBe(200)
  const publish = await internalPost(request, '/api/internal/v1/editions/publish', {
    edition_date: baseDate,
    generation_id: generationId,
  })
  expect(publish.status(), await publish.text()).toBe(200)
  return generationId
}

test.describe('Front-line reader and follow-up loop', () => {
  test('login, read, highlight, follow, sync result, archive, cancel and logout', async ({
    page,
    browser,
    request,
  }) => {
    assertEnv()
    await seedBaseEdition(request)

    await page.goto('/login')
    await expect(page.getByRole('heading', { name: '登录阅读器' })).toBeVisible()
    await shot(page, 'desktop-login')
    await page.getByPlaceholder('输入管理员用户名').fill(username)
    await page.getByPlaceholder('输入密码').fill(password)
    await page.getByRole('button', { name: /进入 Front-line/ }).click()
    await page.waitForURL(/\/editions\/\d{4}-\d{2}-\d{2}$/)
    await page.goto('/editions/' + baseDate)
    await expect(page.getByRole('heading', { name: '12月26日，星期六' })).toBeVisible()
    await expect(page.getByText('开源模型进入协同推理阶段，工具调用成为默认能力').first()).toBeVisible()
    await shot(page, 'desktop-reader')

    // Open the article and verify content + sources.
    await page.getByRole('link', { name: '开源模型进入协同推理阶段，工具调用成为默认能力', exact: true }).click()
    await page.waitForURL('**/editions/' + baseDate + '/items/**')
    await expect(page.getByRole('heading', { name: '开源模型进入协同推理阶段，工具调用成为默认能力' })).toBeVisible()
    await expect(page.getByText('模型官方技术报告')).toBeVisible()

    // Programmatically select an exact phrase in the rendered article body.
    const phrase = '何时停止调用、如何验证中间结果'
    const selected = await page.evaluate((needle) => {
      const root = document.querySelector('.article-body')
      if (!root) return ''
      const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
      let node = walker.nextNode()
      while (node) {
        const text = node.textContent || ''
        const index = text.indexOf(needle)
        if (index >= 0) {
          const range = document.createRange()
          range.setStart(node, index)
          range.setEnd(node, index + needle.length)
          const selection = window.getSelection()
          selection?.removeAllRanges()
          selection?.addRange(range)
          document.dispatchEvent(new Event('selectionchange'))
          return needle
        }
        node = walker.nextNode()
      }
      return ''
    }, phrase)
    expect(selected).toBe(phrase)

    await expect(page.getByText('关注这一段')).toBeVisible()
    await expect(page.getByText('已选中 ' + phrase.length + ' 字').first()).toBeVisible()
    await shot(page, 'desktop-article-selection')
    const noteText = '重点看失败恢复与中间结果校验 ' + Date.now()
    await page.getByRole('radio', { name: /持续关注/ }).click()
    await page.getByPlaceholder(/重点看失败恢复如何实现/).fill(noteText)
    await page.getByRole('button', { name: '保存关注' }).click()
    await expect(page.getByText('已保存：持续关注')).toBeVisible()
    await expect(page.getByText('本文的划词').first()).toBeVisible()
    await expect(page.getByText('“何时停止调用、如何验证中间结果”').first()).toBeVisible()

    // Follow-up management: pause / resume (scoped to this run's card).
    await page.getByRole('link', { name: '我的关注', exact: true }).click()
    await page.waitForURL('**/follow-ups')
    await expect(page.getByRole('heading', { name: '我的关注' })).toBeVisible()
    const card = page.locator('article').filter({ hasText: noteText })
    await expect(card).toBeVisible()
    await expect(card.getByText('持续关注中')).toBeVisible()
    await shot(page, 'desktop-followups-active')
    await card.getByRole('button', { name: /暂停/ }).click()
    await expect(page.getByText('已暂停持续关注')).toBeVisible()
    await expect(card.getByText('已暂停')).toBeVisible()
    await card.getByRole('button', { name: /恢复/ }).click()
    await expect(page.getByText('已恢复持续关注')).toBeVisible()
    await expect(card.getByText('持续关注中')).toBeVisible()

    // Open detail and verify an empty history before any NAS pull.
    await card.getByRole('link', { name: '查看结果' }).click()
    await page.waitForURL(/\/follow-ups\/[0-9a-f-]+$/)
    const followUpId = page.url().split('/').pop() || ''
    expect(followUpId).toMatch(/^[0-9a-f-]+$/)
    await expect(page.getByRole('heading', { name: '开源模型进入协同推理阶段，工具调用成为默认能力' })).toBeVisible()
    await expect(page.getByText('尚无执行记录')).toBeVisible()

    // Simulate Foundation pulling the continuous follow-up and returning a published result.
    const pull = await internalPost(request, '/api/internal/v1/follow-runs/pull', {
      edition_date: targetDate,
      limit: 50,
    })
    expect(pull.status(), await pull.text()).toBe(200)
    const pullBody = (await pull.json()) as {
      runs: Array<{ follow_run_id: string; follow_up_id: string; target_edition_date: string }>
    }
    const run = pullBody.runs.find((item) => item.follow_up_id === followUpId)
    expect(run, 'expected a pending run for the newly created continuous follow-up').toBeTruthy()
    const resultGen = 'e2e-' + Date.now() + '-result'
    const resultUpload = await internalPost(request, '/api/internal/v1/editions/upload', {
      schema_version: 1,
      generation_id: resultGen,
      edition_date: targetDate,
      sections: [
        {
          kind: 'follow_up',
          status: 'ready',
          brief_markdown: '关注追踪：协同推理的失败恢复与结果校验有了新的实验记录。',
          items: [
            {
              client_item_key: 'follow_e2e_1',
              title: '持续关注的新进展：协同推理实验更新',
              summary: '新的实验补充了中间结果校验的细节，并给出了失败恢复的对比数据。',
              detail_markdown:
                '## 新进展\n\n新的实验补充了**中间结果校验**的细节。\n\n- 失败恢复后可以复用已完成步骤\n- 校验节点减少了无效工具调用\n\n来源提供了可复现的实验设置说明。',
              published_at: null,
              event_key: 'event_follow_e2e_1',
              follow_run_id: run!.follow_run_id,
              importance: 8,
              sort_order: 1,
              sources: [
                {
                  source_key: 's1',
                  title: '最新实验记录与复现说明',
                  url: 'https://example.net/experiment-update',
                  site_name: 'Example Lab',
                  published_at: null,
                  provider: 'tavily',
                },
              ],
            },
          ],
        },
      ],
    })
    expect(resultUpload.status(), await resultUpload.text()).toBe(200)
    const resultPublish = await internalPost(request, '/api/internal/v1/editions/publish', {
      edition_date: targetDate,
      generation_id: resultGen,
    })
    expect(resultPublish.status(), await resultPublish.text()).toBe(200)
    const ack = await internalPost(request, '/api/internal/v1/follow-runs/ack', {
      follow_run_id: run!.follow_run_id,
      generation_id: resultGen,
      edition_date: targetDate,
      status: 'completed',
      result_item_key: 'follow_e2e_1',
    })
    expect(ack.status(), await ack.text()).toBe(200)

    await page.reload()
    await expect(page.getByText('持续关注的新进展：协同推理实验更新')).toBeVisible()
    await expect(page.getByText(/有新进展/).first()).toBeVisible()
    await expect(page.getByRole('link', { name: '最新实验记录与复现说明' })).toBeVisible()
    await shot(page, 'desktop-followup-detail')

    // Capture mobile pages while the session is still valid.
    const storageState = await page.context().storageState()
    const mobileContext = await browser.newContext({
      viewport: { width: 390, height: 844 },
      deviceScaleFactor: 2,
      isMobile: true,
      hasTouch: true,
      storageState,
    })
    const mobilePage = await mobileContext.newPage()
    await mobilePage.goto('/editions/' + baseDate)
    await expect(mobilePage.getByRole('heading', { name: '12月26日，星期六' })).toBeVisible()
    await shot(mobilePage, 'mobile-reader')
    await mobilePage.getByRole('link', { name: '开源模型进入协同推理阶段，工具调用成为默认能力', exact: true }).click()
    await mobilePage.waitForURL('**/editions/' + baseDate + '/items/**')
    await expect(
      mobilePage.getByRole('heading', { name: '开源模型进入协同推理阶段，工具调用成为默认能力' }),
    ).toBeVisible()
    await shot(mobilePage, 'mobile-article')
    await mobileContext.close()

    // Archive page lists the seeded edition.
    await page.getByRole('link', { name: '新闻归档', exact: true }).click()
    await page.waitForURL('**/archive')
    await expect(page.getByRole('heading', { name: '新闻归档' })).toBeVisible()
    await expect(page.getByText(/模型工具链继续收敛/).first()).toBeVisible()
    await expect(page.getByText(/4 条新闻/).first()).toBeVisible()
    await shot(page, 'desktop-archive')

    // Cancel the follow-up and confirm history is retained.
    await page.getByRole('link', { name: '我的关注', exact: true }).click()
    await page.waitForURL('**/follow-ups')
    const resultCard = page.locator('article').filter({ hasText: noteText })
    await expect(resultCard.getByText('持续关注的新进展：协同推理实验更新')).toBeVisible()
    await shot(page, 'desktop-followups-result')
    await resultCard.getByRole('button', { name: /取消/ }).click()
    await expect(page.getByRole('heading', { name: '取消这条关注？' })).toBeVisible()
    await page.getByRole('button', { name: '确认取消' }).click()
    await expect(page.getByText('已取消该关注，历史执行记录仍会保留')).toBeVisible()
    await expect(resultCard.getByText('已取消')).toBeVisible()

    // Logout through the account menu.
    await page.getByRole('button', { name: '账号菜单' }).click()
    await page.getByRole('menuitem', { name: /退出登录/ }).click()
    await page.waitForURL('**/login')
    await expect(page.getByRole('heading', { name: '登录阅读器' })).toBeVisible()
  })
})
