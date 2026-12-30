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

// Check the whole plan before rendering anything, so a typo does not stop a batch halfway.
function validatePlan(plan) {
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
// Rush Duel cards print only the card number, without a password.
// It must be cleared after the import, which fills an empty password from the card database.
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
	await page.waitForTimeout(1500)
	if (card.layout === CardLayout.rushduel) {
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
	await page.waitForTimeout(1500)

	// after the art: any later card update would bring back the automatic size
	if (card.textFont) {
		await page.evaluate(setEffectTextSize, {font: card.textFont, scaleY: card.textScaleY})
	}
	await page.evaluate(pinCardToCorner, cardID)
	await page.waitForTimeout(300)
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
}

async function main() {
	let plan = JSON.parse(fs.readFileSync(process.argv[2], "utf8"))
	validatePlan(plan)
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
	process.exit(1)
})
