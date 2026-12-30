import {test, expect} from "@playwright/test"

// fontCardName (web/font/YGOSmallCaps.ttf) has no "@" glyph,
// so a second font file supplies it, loaded when the page opens.
test("card name with @ uses the bundled glyph and is measured correctly on the first render", async ({page}) => {
    // GIVEN the card editor is open
    const fileURL = "file://" + __dirname + "/../web/index.html"
    await page.goto(fileURL)
    await page.waitForLoadState("load")
    await page.waitForTimeout(500)

    // WHEN a card with "@" in its name is loaded (card ID 14851, "Wind Pegasus @Ignister")
    const readTransform = () => {
        const name = document.querySelector("#RenderCardName > div") as HTMLElement
        return name.style.transform
    }
    await page.evaluate(() => {
        ;(window as any).loadDevTestCardByID("14851")
    })
    const firstTransform = await page.evaluate(readTransform)

    // THEN the "@" glyph is already loaded from the bundled font
    const loadedAtFonts = await page.evaluate(() => {
        let count = 0
        document.fonts.forEach((font) => {
            if (font.family.includes("fontCardName") && font.unicodeRange === "U+40" && font.status === "loaded") {
                count++
            }
        })
        return count
    })
    expect(loadedAtFonts).toBe(1)

    // THEN rendering again does not change the width of the name
    await page.waitForTimeout(500)
    await page.evaluate(() => {
        ;(window as any).eval("renderCard(GlobalCard)")
    })
    expect(await page.evaluate(readTransform)).toBe(firstTransform)
})
