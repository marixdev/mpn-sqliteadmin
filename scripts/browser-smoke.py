"""Verify the HTML/JS fragment against the Go fixture, never a real database."""
import os
import pathlib
from playwright.sync_api import sync_playwright, expect

origin = os.environ.get("MPN_TEST_URL", "http://127.0.0.1:8090")
out = pathlib.Path("test-results")
out.mkdir(exist_ok=True)
with sync_playwright() as p:
    browser = p.chromium.launch()
    page = browser.new_page(viewport={"width": 390, "height": 844})
    errors, external = [], []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.on("request", lambda req: external.append(req.url) if not req.url.startswith(origin) else None)
    page.goto(origin + "/databases/sqlite/manage?site=blog&name=example")
    expect(page.get_by_text("before", exact=True)).to_be_visible()
    expect(page.get_by_text("9007199254740993", exact=True)).to_be_visible()
    expect(page.get_by_text("<script>window.fakeInjected=true</script>", exact=True)).to_have_count(1)
    assert page.evaluate("window.fakeInjected === undefined")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.screenshot(path=str(out / "mobile.png"))

    page.get_by_role("button", name="Sửa value", exact=True).click()
    page.get_by_role("textbox", name="Giá trị").fill("after")
    page.get_by_role("button", name="Lưu", exact=True).click()
    expect(page.get_by_text("after", exact=True)).to_be_visible()
    page.get_by_role("checkbox", name="Chọn bản ghi 1").check()
    page.get_by_role("button", name="Xóa đã chọn (1)", exact=True).click()
    page.get_by_role("alert").get_by_role("button", name="Xóa đã chọn", exact=True).click()
    expect(page.locator("#sq-body").get_by_text("Không có bản ghi phù hợp", exact=True)).to_be_visible()

    page.set_viewport_size({"width": 1280, "height": 800})
    page.goto(origin + "/databases/sqlite/manage?site=blog&name=readonly")
    expect(page.get_by_text("after", exact=True)).to_be_visible()
    expect(page.locator("#sq-readonly")).to_be_visible()
    expect(page.get_by_role("button", name="Sửa value", exact=True)).to_have_count(0)
    expect(page.get_by_role("checkbox")).to_have_count(0)
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.screenshot(path=str(out / "desktop.png"))
    page.evaluate("document.documentElement.classList.add('dark')")
    page.screenshot(path=str(out / "dark.png"))
    assert not errors, errors
    assert not external, external
    browser.close()
print("PASS: mobile, desktop, dark theme, edit, confirmed deletion, read-only, safe text rendering, no external requests")
