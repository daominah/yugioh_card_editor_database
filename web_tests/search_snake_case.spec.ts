import {test, expect, Page} from "@playwright/test"

async function searchCard(page: Page, query: string) {
    await page.locator("#SearchCardQuery").fill(query)
    await page.locator("#SearchCardDatabase").click()
    return {
        cardNames: await page.locator("#SearchCardResult .searchRow > div:first-child").allTextContents(),
        pageInfo: await page.locator("#SearchPageInfo").textContent(),
    }
}

test("searching a snake_case card name gives the same results as the name with spaces", async ({page}) => {
    // GIVEN the card editor is open,
    // and the user knows what searching "blue eyes white dragon" finds
    const fileURL = "file://" + __dirname + "/../web/index.html"
    await page.goto(fileURL)
    await page.waitForLoadState("load")
    const expected = await searchCard(page, "blue eyes white dragon")
    expect(expected.cardNames[0]).toBe("Blue-Eyes White Dragon")

    // WHEN the user searches the same name written in snake_case, like in a file name
    const actual = await searchCard(page, "blue_eyes_white_dragon")

    // THEN the user sees the same cards and the same total,
    // and the search box keeps the text as typed
    expect(actual).toEqual(expected)
    await expect(page.locator("#SearchCardQuery")).toHaveValue("blue_eyes_white_dragon")
})
