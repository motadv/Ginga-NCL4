-- On its start, draws a navy card with a white frame, a yellow box, a red badge composed from an
-- offscreen canvas, a teal three-quarter disc and the word CANVAS, flushes it as one batch, and posts
-- the canvas size it drew on (D.4.3-D.4.6, ADR nclua).
event.register(function(evt)
    if evt.class ~= 'ncl' or evt.type ~= 'presentation' or evt.action ~= 'start' or evt.label ~= '' then
        return
    end
    local w, h = canvas:attrSize()
    canvas:attrColor('navy')
    canvas:clear()
    canvas:attrColor('white')
    canvas:drawRect('frame', 0, 0, w, h)
    canvas:attrColor('yellow')
    canvas:drawRect('fill', 20, 20, 120, 80)
    local badge = canvas:new(80, 40)
    badge:attrColor('red')
    badge:clear()
    canvas:compose(40, 130, badge)
    canvas:attrColor('teal')
    canvas:drawEllipse('fill', 320, 120, 100, 100, 0, 270)
    canvas:attrColor('white')
    canvas:attrFont('Noto Sans', 28, 'bold')
    canvas:drawText(160, 30, 'CANVAS')
    canvas:flush()
    event.post('out', {class = 'user', canvas = w .. 'x' .. h})
end)
