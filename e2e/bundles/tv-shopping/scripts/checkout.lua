-- The checkout screen: it draws the total a set of its total property gives it, whether the set reaches
-- the script before or after its start (A.4.5 pp.187-188, D.4).
local total
local started = false

local function draw()
    local w, h = canvas:attrSize()
    canvas:attrColor('white')
    canvas:clear()
    canvas:attrColor('navy')
    canvas:drawRect('fill', 0, 0, w, 70)
    canvas:attrColor('white')
    canvas:attrFont('Noto Sans', 32, 'bold')
    canvas:drawText(20, 16, 'CHECKOUT')
    canvas:attrColor('black')
    canvas:attrFont('Noto Sans', 28, 'bold')
    canvas:drawText(20, 110, 'TOTAL')
    canvas:attrFont('Noto Sans', 56, 'bold')
    canvas:drawText(20, 160, total and ('R$ ' .. total) or '...')
    canvas:attrColor('green')
    canvas:drawRect('fill', 0, h - 90, w, 90)
    canvas:attrColor('white')
    canvas:attrFont('Noto Sans', 28, 'bold')
    canvas:drawText(20, h - 65, 'THANK YOU FOR SHOPPING')
    canvas:flush()
end

event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        started = true
        draw()
    elseif evt.type == 'attribution' and evt.action == 'start' and evt.name == 'total' then
        total = evt.value
        if started then
            draw()
        end
        -- The script ends the attribution the set began (A.4.2.6 p.183, ADR nclua).
        event.post('out', {class = 'ncl', type = 'attribution', name = 'total', action = 'stop'})
    end
end, 'ncl')
