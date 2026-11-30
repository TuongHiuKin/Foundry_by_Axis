import { expect, test } from '@playwright/test'
import { createProduct, register, uniqueEmail } from './helpers'

test('user upvotes a product and can take the vote back', async ({ page }) => {
  const title = `Vote target ${Date.now()}`
  await register(page, 'Voter', uniqueEmail('voter'))
  await createProduct(page, title, 'San pham de vote')

  await page.getByRole('button', { name: 'Vote', exact: true }).click()
  await expect(page.getByRole('button', { name: 'Bỏ vote' })).toHaveText('▲ 1')
  await page.getByRole('button', { name: 'Bỏ vote' }).click()
  await expect(page.getByRole('button', { name: 'Vote', exact: true })).toHaveText('▲ 0')
})

test('author and tester reply to each other under a feedback', async ({ browser }) => {
  const title = `Reply target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Nut dang nhap kho thay')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.getByText('Nut dang nhap kho thay')).toBeVisible()

  await authorPage.reload()
  await authorPage.getByLabel('Trả lời góp ý của Nguoi thu').fill('Cam on, minh se doi mau nut')
  await authorPage.getByRole('button', { name: 'Trả lời' }).click()
  await expect(authorPage.getByText('Cam on, minh se doi mau nut')).toBeVisible()
  await expect(authorPage.getByText('Tác giả', { exact: true })).toBeVisible()

  await testerPage.reload()
  await testerPage.getByLabel('Trả lời góp ý của Nguoi thu').fill('Mau cam la on')
  await testerPage.getByRole('button', { name: 'Trả lời' }).click()
  await expect(testerPage.getByText('Mau cam la on')).toBeVisible()
  await authorPage.close()
  await testerPage.close()
})

test('author marks a feedback as fixed', async ({ browser }) => {
  const title = `Status target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Trang tai cham')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.locator('.status')).toHaveText('Mới')

  await authorPage.reload()
  await authorPage.getByLabel('Trạng thái góp ý của Nguoi thu').selectOption('done')
  await expect(authorPage.getByText('Tác giả đã xử lý 1/1 góp ý')).toBeVisible()

  await testerPage.reload()
  await expect(testerPage.locator('.status')).toHaveText('Đã sửa')
  await expect(testerPage.getByLabel('Trạng thái góp ý của Nguoi thu')).toHaveCount(0)
  await authorPage.close()
  await testerPage.close()
})

test('tester gets a notification when the author replies', async ({ browser }) => {
  const title = `Notify target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Thieu nut quay lai')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.getByText('Thieu nut quay lai')).toBeVisible()

  await authorPage.reload()
  await expect(authorPage.getByRole('link', { name: 'Thông báo (1 chưa đọc)' })).toBeVisible()
  await authorPage.getByLabel('Trả lời góp ý của Nguoi thu').fill('Da them nut')
  await authorPage.getByRole('button', { name: 'Trả lời' }).click()
  await expect(authorPage.getByText('Da them nut')).toBeVisible()

  await testerPage.goto('/notifications')
  await expect(testerPage.getByText(`Tac gia đã trả lời góp ý trên sản phẩm ${title}`)).toBeVisible()
  await testerPage.getByText(`Tac gia đã trả lời góp ý trên sản phẩm ${title}`).click()
  await expect(testerPage.getByRole('heading', { level: 1, name: title })).toBeVisible()
  await expect(testerPage.getByRole('link', { name: 'Thông báo (0 chưa đọc)' })).toBeVisible()
  await authorPage.close()
  await testerPage.close()
})

test('user edits the public profile and others can see it', async ({ page, browser }) => {
  const title = `Profile product ${Date.now()}`
  const email = uniqueEmail('profile')
  await register(page, 'Chu ho so', email)
  await createProduct(page, title, 'San pham tren ho so')

  await page.goto('/dashboard')
  await page.getByLabel('Giới thiệu').fill('Sinh vien lam app hoc tu vung')
  await page.getByLabel('Ảnh đại diện').fill('https://drive.google.com/file/d/1AbCdE/view?usp=sharing')
  await expect(page.getByAltText('Xem trước ảnh')).toHaveAttribute('src', 'https://drive.google.com/thumbnail?id=1AbCdE&sz=w800')
  await page.getByRole('button', { name: 'Lưu hồ sơ' }).click()
  await expect(page.getByText('Đã lưu hồ sơ.')).toBeVisible()

  const visitor = await browser.newPage()
  await visitor.goto('/')
  await visitor.getByPlaceholder('Tìm sản phẩm...').fill(title)
  await visitor.getByRole('heading', { name: title }).click()
  await visitor.getByRole('link', { name: 'Chu ho so' }).click()
  await expect(visitor.getByRole('heading', { level: 1, name: 'Chu ho so' })).toBeVisible()
  await expect(visitor.getByText('Sinh vien lam app hoc tu vung')).toBeVisible()
  await expect(visitor.getByRole('heading', { name: title })).toBeVisible()
  await expect(visitor.getByText(email)).toHaveCount(0)
  await visitor.close()
})

test('author posts a version that fixes a feedback', async ({ browser }) => {
  const title = `Changelog target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Chu qua nho')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.getByText('Chu qua nho')).toBeVisible()

  await authorPage.reload()
  await authorPage.getByRole('button', { name: '+ Đăng phiên bản mới' }).click()
  await authorPage.getByPlaceholder('Tên phiên bản, ví dụ v1.1').fill('v1.1')
  await authorPage.getByPlaceholder('Bản này thay đổi gì?').fill('Tang co chu')
  await authorPage.getByRole('checkbox').check()
  await authorPage.getByRole('button', { name: 'Đăng phiên bản' }).click()
  await expect(authorPage.locator('.version').getByText('v1.1')).toBeVisible()
  await expect(authorPage.getByText('✓ Đã sửa góp ý của')).toBeVisible()
  await expect(authorPage.locator('.status')).toHaveText('Đã sửa')
  await authorPage.close()
  await testerPage.close()
})

test('leaderboard page shows this week and contributors tab', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'Xếp hạng' }).click()
  await expect(page.getByRole('heading', { name: 'Bảng xếp hạng' })).toBeVisible()
  await expect(page.getByText(/^Tuần này ·/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Tuần sau →' })).toBeDisabled()
  await page.getByRole('button', { name: '← Tuần trước' }).click()
  await expect(page.getByRole('button', { name: 'Tuần sau →' })).toBeEnabled()
  await page.getByRole('tab', { name: 'Người góp ý hàng đầu' }).click()
  await expect(page.getByText('Điểm từ góp ý viết trong 30 ngày qua', { exact: false })).toBeVisible()
})

test('fixed feedback gives the writer reputation points', async ({ browser }) => {
  const title = `Points target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can gop y')
  const productUrl = authorPage.url()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi diem', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByPlaceholder('Bạn thấy sản phẩm thế nào?').fill('Thieu nut quay lai')
  await testerPage.getByRole('button', { name: 'Gửi góp ý' }).click()
  await expect(testerPage.getByText('Thieu nut quay lai')).toBeVisible()

  await authorPage.reload()
  await authorPage.getByLabel('Trạng thái góp ý của Nguoi diem').selectOption('done')
  await expect(authorPage.getByText('Tác giả đã xử lý 1/1 góp ý')).toBeVisible()

  await testerPage.getByRole('link', { name: /Chào, Nguoi diem/ }).click()
  await expect(testerPage.getByText('12 điểm uy tín')).toBeVisible()
  await authorPage.close()
  await testerPage.close()
})

test('author sets a trial mission and sees the tester answer', async ({ browser }) => {
  const title = `Mission target ${Date.now()}`
  const authorPage = await browser.newPage()
  await register(authorPage, 'Tac gia', uniqueEmail('author'))
  await createProduct(authorPage, title, 'Can nguoi thu')
  const productUrl = authorPage.url()

  await authorPage.getByRole('button', { name: '+ Đặt nhiệm vụ cho người thử' }).click()
  await authorPage.getByLabel('Tên nhiệm vụ 1').fill('Tao mot ghi chu')
  await authorPage.getByLabel('Câu hỏi nhiệm vụ 1').fill('Ban mat bao lau?')
  await authorPage.getByRole('button', { name: 'Lưu nhiệm vụ' }).click()
  await expect(authorPage.getByText('1. Tao mot ghi chu')).toBeVisible()

  const testerPage = await browser.newPage()
  await register(testerPage, 'Nguoi thu', uniqueEmail('tester'))
  await testerPage.goto(productUrl)
  await testerPage.getByLabel('Trả lời nhiệm vụ Tao mot ghi chu').fill('Khoang 2 phut')
  await testerPage.getByRole('button', { name: 'Đã làm xong' }).click()
  await expect(testerPage.getByText('✓ 1. Tao mot ghi chu')).toBeVisible()
  await expect(testerPage.getByText('1 người đã làm')).toBeVisible()

  await authorPage.reload()
  await expect(authorPage.getByText('Câu trả lời của người thử')).toBeVisible()
  await expect(authorPage.getByText(': Khoang 2 phut')).toBeVisible()
  await authorPage.close()
  await testerPage.close()
})
