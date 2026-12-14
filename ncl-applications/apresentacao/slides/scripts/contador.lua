-- The slide counter: draws "page/TOTAL" right-aligned in the deck's note grey, redrawn each time main.ncl sets
-- its page property as a slide begins (D.4.5, D.5.5 pp.385-386).
local TOTAL = 11
local page = '1'
local started = false

local function draw()
    local w, h = canvas:attrSize()
    canvas:attrColor(0, 0, 0, 0)
    canvas:clear()
    canvas:attrColor(0x6b, 0x6b, 0x6b, 255)
    canvas:attrFont('sans-serif', 26)
    canvas:drawTextRect(0, 0, w, h, page .. '/' .. TOTAL, 'right')
    canvas:flush()
end

event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        started = true
        draw()
    elseif evt.type == 'attribution' and evt.action == 'start' and evt.name == 'page' then
        page = evt.value
        if started then
            draw()
        end
        -- The script ends the attribution the set began (A.4.2.6 p.183).
        event.post('out', {class = 'ncl', type = 'attribution', name = 'page', action = 'stop'})
    end
end, 'ncl')
