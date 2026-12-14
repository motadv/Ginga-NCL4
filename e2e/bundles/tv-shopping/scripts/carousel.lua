-- The shop's carousel: the show's three products as photo cards in a row, a highlight under the chosen one,
-- its name, price and stock, page dots and the basket badge (D.4).
--
-- What the document sees of it (main.ncl, A.4.5 pp.187-188):
--   product      set by the document to a product's id; the carousel moves to that product
--   buy          an area started and stopped at each purchase, so a link can react to it (D.5.5 p.386)
--   basketEmpty  and total: functions the document reads as properties
-- With the keys, CURSOR_LEFT and CURSOR_RIGHT choose a product and ENTER buys it (D.5.3 p.385).

local products = {
    {id = 'sneakers', name = 'SNEAKERS', price = 199, stock = 12, photo = '../shared/product-sneakers.png'},
    {id = 'lamp', name = 'LAMP', price = 89, stock = 5, photo = '../shared/product-lamp.png'},
    {id = 'sofa', name = 'SOFA', price = 1299, stock = 2, photo = '../shared/product-sofa.png'},
}
local cardX = {20, 200, 380}

local chosen = 1
local basket = {count = 0, total = 0}
local highlightX = cardX[chosen]
local sliding = false
-- The document can set product before the carousel is on screen; then there is nothing to draw yet.
local onScreen = false

local function indexOf(id)
    for i, product in ipairs(products) do
        if product.id == id then
            return i
        end
    end
end

local function stockLine(product)
    if product.stock == 0 then
        return 'SOLD OUT'
    elseif product.stock <= 3 then
        return 'ONLY ' .. product.stock .. ' LEFT'
    end
    return 'IN STOCK ' .. product.stock
end

local function drawTitleAndBasket(w)
    canvas:attrColor('white')
    canvas:attrFont('Noto Sans', 22, 'bold')
    canvas:drawText(20, 12, 'HOME & STYLE')
    canvas:attrColor('yellow')
    canvas:drawRect('fill', w - 236, 8, 220, 32)
    canvas:attrColor('black')
    canvas:attrFont('Noto Sans', 18, 'bold')
    canvas:drawText(w - 226, 13, 'BASKET ' .. basket.count .. '   R$ ' .. basket.total)
end

local function drawCards()
    for i, product in ipairs(products) do
        canvas:compose(cardX[i], 60, product.card)
    end
    canvas:attrColor('yellow')
    canvas:drawRect('fill', highlightX, 156, 160, 10)
end

local function drawChosenProduct()
    local product = products[chosen]
    canvas:attrColor('white')
    canvas:attrFont('Noto Sans', 40, 'bold')
    canvas:drawText(20, 180, product.name)
    canvas:attrFont('Noto Sans', 30, 'bold')
    canvas:drawText(20, 236, 'R$ ' .. product.price)
    canvas:attrFont('Noto Sans', 20, 'bold')
    canvas:drawText(20, 284, stockLine(product))
end

local function drawPageDotsAndKeys(w)
    for i = 1, #products do
        canvas:attrColor(i == chosen and 'white' or 'gray')
        canvas:drawEllipse('fill', w / 2 + (i - 2) * 30, 345, 14, 14, 0, 360)
    end
    canvas:attrColor('silver')
    canvas:attrFont('Noto Sans', 16, 'bold')
    canvas:drawText(20, 385, '< >  CHOOSE     OK  BUY     BACK  DONE')
end

local function draw()
    local w = canvas:attrSize()
    canvas:attrColor('navy')
    canvas:clear()
    drawTitleAndBasket(w)
    drawCards()
    drawChosenProduct()
    drawPageDotsAndKeys(w)
    canvas:flush()
end

-- Small steps on event.timer, so the viewer sees the highlight travel rather than jump (D.5.2 p.383).
local function slide()
    local target = cardX[chosen]
    if math.abs(target - highlightX) <= 30 then
        highlightX = target
    elseif target > highlightX then
        highlightX = highlightX + 30
    else
        highlightX = highlightX - 30
    end
    draw()
    if highlightX == target then
        sliding = false
    else
        event.timer(30, slide)
    end
end

local function choose(n)
    chosen = n
    if not onScreen then
        highlightX = cardX[chosen]
        return
    end
    draw()
    if not sliding then
        sliding = true
        event.timer(30, slide)
    end
end

local function buy()
    local product = products[chosen]
    if product.stock == 0 then
        return
    end
    product.stock = product.stock - 1
    basket.count = basket.count + 1
    basket.total = basket.total + product.price
    draw()
    -- A purchase is the buy area's presentation, started and ended at once (D.5.5 p.386).
    event.post('out', {class = 'ncl', type = 'presentation', label = 'buy', action = 'start'})
    event.post('out', {class = 'ncl', type = 'presentation', label = 'buy', action = 'stop'})
end

-- Read by a link's test and a set's $source; only the script knows the basket (A.4.5 p.188).
function basketEmpty()
    return tostring(basket.count == 0)
end

function total()
    return tostring(basket.total)
end

local function onStart()
    for _, product in ipairs(products) do
        product.card = assert(canvas:new(product.photo))
        product.card:attrScale(160, true)
    end
    onScreen = true
    draw()
end

local function onProductSet(id)
    local n = indexOf(id)
    if n then
        choose(n)
    end
    -- The script ends the attribution the set began (A.4.2.6 p.183, ADR nclua).
    event.post('out', {class = 'ncl', type = 'attribution', name = 'product', action = 'stop'})
end

event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        onStart()
    elseif evt.type == 'attribution' and evt.action == 'start' and evt.name == 'product' then
        onProductSet(evt.value)
    end
end, 'ncl')

event.register(function(evt)
    if evt.type ~= 'press' then
        return
    end
    if evt.key == 'CURSOR_RIGHT' then
        choose(chosen % #products + 1)
    elseif evt.key == 'CURSOR_LEFT' then
        choose((chosen - 2) % #products + 1)
    elseif evt.key == 'ENTER' then
        buy()
    end
end, 'key')
