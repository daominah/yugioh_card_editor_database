// Render card images with the web editor in a visible Firefox,
// and put each old image next to its new one for comparison.
// Usage: node render_cards.cjs {planFile}
// The plan format is described in SKILL.md of this directory.
// Files outside the plan's outputDir are only read.

let fs = require("fs")
let path = require("path")
let {pathToFileURL} = require("url")

let RepoDir = path.resolve(__dirname, "..", "..", "..")
let {firefox} = require(path.join(RepoDir, "web_tests", "node_modules", "playwright-core"))

let CardLayout = {
	standard: "standard",
	rushduel: "rushduel",
}

// The card is 1180x1720, shown at half scale on a screen with 2 device pixels per CSS pixel.
let HalfWidth = 590
let HalfHeight = 860

// The same host as getArtHost() in web/index.js for the 2048px resolution.
let DefaultArtHost = "https://mdygo2048.daominah.uk"

// A bigger font leaves fewer lines, so a strong stretch makes its letters look too narrow.
function getMaxTextScaleY(textFont) {
	return textFont > 32 ? 1.1 : 1.2
}

function buildOutputPaths(outputDir, card) {
	let outputs = {
		png: path.join(outputDir, card.name + ".png"),
		oldPng: path.join(outputDir, card.name + "_old.png"),
	}
	// a standard card drawn in the Rush Duel layout shares the JSON of its standard version
	if (!card.name.endsWith("_rd")) {
		outputs.json = path.join(outputDir, card.name + ".json")
	}
	return outputs
}

// In the Rush Duel layout, the password is shown only on a standard card without an art number:
// a Rush Duel card has no password, and with "art2" the bottom line has no room for it.
function checkIsPasswordHidden(card, data) {
	if (card.layout !== CardLayout.rushduel) {
		return false
	}
	let isStandardCard = card.name.endsWith("_rd")
	let hasArtNumber = /art([2-9]|[1-9]\d)/.test(data.MiscKonamiCardID)
	return !isStandardCard || hasArtNumber
}

// Return the problem as text, or "" if the editor can load the default art of the card.
// The editor asks the host for "{artID}.png" and never reports a missing file,
// so without this check the render waits for it until the timeout.
async function findDefaultArtProblem(card) {
	let data = JSON.parse(fs.readFileSync(card.sourceJson, "utf8"))
	Object.assign(data, card.fields)
	// a card ID like "13671 art2" matches no file, and makes the editor ignore AltArtID
	if (!/^\d+$/.test(data.MiscKonamiCardID)) {
		return card.name + ': no default art for card ID "' + data.MiscKonamiCardID + '", set "art"'
	}
	let url = DefaultArtHost + "/" + (data.AltArtID || data.MiscKonamiCardID) + ".png"
	let response
	try {
		response = await fetch(url, {method: "HEAD", signal: AbortSignal.timeout(15000)})
	} catch (err) {
		return card.name + ": cannot reach the default art " + url + ": " + err.message
	}
	if (!response.ok) {
		return card.name + ": no default art at " + url + " (" + response.status + '), set "art"'
	}
	return ""
}

// Check the whole plan before rendering anything, so a typo does not stop a batch halfway.
async function validatePlan(plan) {
	let problems = []
	let names = {}
	for (let i = 0; i < plan.cards.length; i++) {
		let card = plan.cards[i]
		if (names[card.name]) {
			problems.push(card.name + ": listed twice")
		}
		names[card.name] = true
		if (!CardLayout[card.layout]) {
			problems.push(card.name + ": unknown layout " + card.layout)
		}
		if (Boolean(card.textFont) !== Boolean(card.textScaleY)) {
			problems.push(card.name + ": textFont and textScaleY must be set together")
		}
		if (card.textFont && card.textScaleY > getMaxTextScaleY(card.textFont)) {
			let max = getMaxTextScaleY(card.textFont)
			problems.push(card.name + ": textScaleY is over " + max + " for textFont " + card.textFont)
		}
		let inputs = [card.sourceJson]
		// without an art file, the editor loads its default art
		if (card.art !== undefined) {
			inputs.push(card.art)
		}
		if (card.oldPng) {
			inputs.push(card.oldPng)
		}
		for (let k = 0; k < inputs.length; k++) {
			if (!inputs[k] || !fs.existsSync(inputs[k])) {
				problems.push(card.name + ": input not found: " + inputs[k])
			}
		}
		let outputs = Object.values(buildOutputPaths(plan.outputDir, card))
		for (let k = 0; k < outputs.length; k++) {
			if (fs.existsSync(outputs[k])) {
				problems.push(card.name + ": output already exists: " + outputs[k])
			}
		}
	}
	if (problems.length === 0) {
		let checks = []
		for (let i = 0; i < plan.cards.length; i++) {
			if (plan.cards[i].art === undefined) {
				checks.push(findDefaultArtProblem(plan.cards[i]))
			}
		}
		let artProblems = await Promise.all(checks)
		for (let i = 0; i < artProblems.length; i++) {
			if (artProblems[i]) {
				problems.push(artProblems[i])
			}
		}
	}
	if (problems.length > 0) {
		throw new Error("plan has problems, nothing rendered:\n" + problems.join("\n"))
	}
}

// Runs in the page.
function checkIsCardImported(want) {
	let keys = Object.keys(want)
	for (let i = 0; i < keys.length; i++) {
		if (GlobalCard[keys[i]] !== want[keys[i]]) {
			return false
		}
	}
	return true
}

// Runs in the page.
function checkIsArtShown(want) {
	let img = document.getElementById(want.imgID)
	let data = img.src.split(",")[1] || ""
	return (
		data.length === want.length && data.endsWith(want.tail) && img.complete && img.naturalWidth > 0
	)
}

// Runs in the page.
// The default art comes from a remote host: true only when it is fully downloaded.
function checkIsDefaultArtShown(want) {
	let host = getArtHost() + "/"
	if (!document.getElementById(want.imgID).src.startsWith(host)) {
		return false
	}
	// a Pendulum card shows the same art in another element
	for (let i = 0; i < document.images.length; i++) {
		let img = document.images[i]
		if (img.src.startsWith(host) && (!img.complete || img.naturalWidth < 2048)) {
			return false
		}
	}
	return true
}

// Runs in the page.
// The password must be cleared after the import, which fills an empty password from the card database.
function clearPassword() {
	byId("CardID").value = toDisplayPasswordAndCardID("", GlobalCard.MiscKonamiCardID)
	updateCardState()
}

// Runs in the page.
// Same as typing in "Your font size" and "Your scaleY" of the editor.
function setEffectTextSize(want) {
	byId("TwitchFont").value = want.font
	byId("TwitchFontScaleY").value = want.scaleY
	twitchFontCardEffect()
}

// Runs in the page.
// The editor's LEGEND mark is a placeholder for now:
// remove this function once the editor draws a proper one.
function hideLegendMark() {
	byId("Rush_Legend").style.display = "none"
}

// Runs in the page.
// In its normal place the card starts at a fraction of a pixel,
// which makes the capture 1 or 2 pixels too wide or shows a strip of page background.
function pinCardToCorner(cardID) {
	let style = document.getElementById(cardID).style
	style.position = "fixed"
	style.left = "0"
	style.top = "0"
	style.margin = "0"
	style.zIndex = "9999"
	// the Pendulum effect box is half transparent:
	// without a background, the page under the card shows through it
	style.backgroundColor = getComputedStyle(document.body).backgroundColor
}

// Runs in the page.
// The bottom-left corner square of the text box spans x 69 to 94, from y 1605 down.
// Dark pixels right above it are text: the frame and its shadow are lighter.
async function checkIsTextNearCorner(pngBase64) {
	let img = new Image()
	img.src = "data:image/png;base64," + pngBase64
	await img.decode()
	let canvas = document.createElement("canvas")
	canvas.width = 20
	canvas.height = 2
	let context = canvas.getContext("2d")
	context.drawImage(img, -91, -1602)
	let pixels = context.getImageData(0, 0, canvas.width, canvas.height).data
	for (let i = 0; i < pixels.length; i += 4) {
		if (0.299 * pixels[i] + 0.587 * pixels[i + 1] + 0.114 * pixels[i + 2] < 70) {
			return true
		}
	}
	return false
}

// Runs in the page.
// On a monster, a black line separates the effect text from ATK and DEF, near y 1564.
// Tails of letters like "p" on the last line of text can touch it.
// A gap of 1 pixel is enough: the owner checked that it is still visible.
async function checkIsTextTouchingAtkLine(pngBase64) {
	let img = new Image()
	img.src = "data:image/png;base64," + pngBase64
	await img.decode()
	let canvas = document.createElement("canvas")
	canvas.width = 990
	canvas.height = 40
	let context = canvas.getContext("2d")
	context.drawImage(img, -95, -1540)
	let pixels = context.getImageData(0, 0, canvas.width, canvas.height).data
	let darkCounts = []
	for (let y = 0; y < canvas.height; y++) {
		let count = 0
		for (let x = 0; x < canvas.width; x++) {
			let i = (y * canvas.width + x) * 4
			if (0.299 * pixels[i] + 0.587 * pixels[i + 1] + 0.114 * pixels[i + 2] < 110) {
				count++
			}
		}
		darkCounts.push(count)
	}
	for (let y = 1; y < canvas.height; y++) {
		// only the line itself is dark over almost the whole width
		if (darkCounts[y] > canvas.width * 0.9) {
			return darkCounts[y - 1] > 0
		}
	}
	throw new Error("cannot find the line above ATK")
}

async function renderCard(page, plan, card) {
	let outputs = buildOutputPaths(plan.outputDir, card)
	let cardID = "RenderCard"
	let imgID = "ImgRenderCardArt"
	if (card.layout === CardLayout.rushduel) {
		cardID = "RenderCardRushduel"
		imgID = "ImgRush_Art"
	}

	let data = JSON.parse(fs.readFileSync(card.sourceJson, "utf8"))
	Object.assign(data, card.fields)
	let newJson = JSON.stringify(data, null, "\t")

	// a fresh page per card, so nothing is left from the previous one
	await page.goto(pathToFileURL(path.join(RepoDir, "web", "index.html")).href)
	await page.evaluate(function (layout) {
		HandleClickScalePage("0.5")
		HandleClickArtResolution("2048")
		handleClickCardLayout(layout)
	}, card.layout)

	// the import replaces the art, so the art must be loaded after it
	await page.setInputFiles("#ImportCardJSONFile", {
		name: card.name + ".json",
		mimeType: "application/json",
		buffer: Buffer.from(newJson),
	})
	await page.waitForFunction(checkIsCardImported, {
		CardName: data.CardName,
		MiscKonamiSet: data.MiscKonamiSet,
		MiscKonamiCardID: data.MiscKonamiCardID,
		MiscYear: data.MiscYear,
	})
	// The editor draws the card again when a font arrives after the page load, and gives no signal:
	// let that finish before changing the card. The font files are local, so 1.6 seconds is ample.
	await page.waitForTimeout(1600)
	if (checkIsPasswordHidden(card, data)) {
		await page.evaluate(clearPassword)
		await page.waitForFunction(checkIsCardImported, {
			MiscKonamiCardID: data.MiscKonamiCardID,
			MiscCardPassword: "",
		})
	}

	let checkArt = checkIsDefaultArtShown
	let wantArt = {imgID: imgID}
	let artNote = "default 2048"
	if (card.art) {
		await page.setInputFiles("#CardArt", card.art)
		let art = fs.readFileSync(card.art).toString("base64")
		checkArt = checkIsArtShown
		wantArt = {imgID: imgID, length: art.length, tail: art.slice(-200)}
		artNote = path.basename(card.art)
	}
	await page.waitForFunction(checkArt, wantArt, {timeout: 120000})
	await page.evaluate(async function () {
		await document.fonts.ready
	})
	// The same redraw can follow a font that only this card uses:
	// it would undo the text size and show the LEGEND mark again.
	await page.waitForTimeout(1600)

	// after the art: any later card update would bring back the automatic size
	if (card.textFont) {
		await page.evaluate(setEffectTextSize, {font: card.textFont, scaleY: card.textScaleY})
	}
	// after the text size: any later card update would show the mark again
	if (card.layout === CardLayout.rushduel) {
		await page.evaluate(hideLegendMark)
	}
	await page.evaluate(pinCardToCorner, cardID)
	// let the browser paint the card at its new place before the capture
	await page.waitForTimeout(400)
	if (!(await page.evaluate(checkArt, wantArt))) {
		throw new Error(card.name + ": the art changed before the capture")
	}
	let png = await page.screenshot({clip: {x: 0, y: 0, width: HalfWidth, height: HalfHeight}})
	let width = png.readUInt32BE(16)
	let height = png.readUInt32BE(20)
	if (width !== HalfWidth * 2 || height !== HalfHeight * 2) {
		throw new Error(card.name + ": wrong size " + width + "x" + height)
	}

	if (outputs.json) {
		fs.writeFileSync(outputs.json, newJson)
	}
	fs.writeFileSync(outputs.png, png)
	let oldNote = "no old image"
	if (card.oldPng) {
		fs.copyFileSync(card.oldPng, outputs.oldPng, fs.constants.COPYFILE_EXCL)
		oldNote = "old: " + path.basename(card.oldPng)
	}
	console.log("ok", card.name, "| art:", artNote, "|", oldNote)
	if (card.layout !== CardLayout.standard) {
		return
	}
	// The text of a Spell or Trap goes down to the corner of the box,
	// the text of a monster stops at the line above ATK.
	let checkIsTextTooLow = checkIsTextNearCorner
	let limit = "the bottom-left corner"
	if (data.CardType === "Monster") {
		checkIsTextTooLow = checkIsTextTouchingAtkLine
		limit = "the line above ATK"
	}
	if (await page.evaluate(checkIsTextTooLow, png.toString("base64"))) {
		let font = card.textFont || (await page.evaluate(() => byId("AutoFont").value))
		console.log(
			"WARNING " + card.name + ": text too close to " + limit + ",",
			"now textFont " + font + ", textScaleY " + (card.textScaleY || 1),
		)
	}
}

async function main() {
	let plan = JSON.parse(fs.readFileSync(process.argv[2], "utf8"))
	await validatePlan(plan)
	fs.mkdirSync(plan.outputDir, {recursive: true})
	let browser = await firefox.launch({headless: false})
	try {
		let page = await browser.newPage({
			viewport: {width: 1800, height: 900},
			deviceScaleFactor: 2,
		})
		for (let i = 0; i < plan.cards.length; i++) {
			await renderCard(page, plan, plan.cards[i])
		}
	} finally {
		await browser.close()
	}
}

main().catch(function (err) {
	console.error(err)
	// process.exit right after a fetch can crash Node on Windows
	process.exitCode = 1
})
