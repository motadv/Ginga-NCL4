-- On its start, measures CENTRED in the document's Bundle Serif and draws it centred on a green card,
-- with white ticks marking the card's middle, then posts the size it measured (D.4.6 p.381, ADR nclua).
event.register(function(evt)
    if evt.class ~= 'ncl' or evt.type ~= 'presentation' or evt.action ~= 'start' or evt.label ~= '' then
        return
    end
    local w, h = canvas:attrSize()
    canvas:attrColor('green')
    canvas:clear()
    canvas:attrColor('white')
    canvas:drawLine(w / 2, 0, w / 2, 10)
    canvas:drawLine(w / 2, h - 10, w / 2, h)
    canvas:attrFont('Bundle Serif', 40)
    local dx, dy = canvas:measureText('CENTRED')
    canvas:drawText(math.floor((w - dx) / 2), math.floor((h - dy) / 2), 'CENTRED')
    canvas:flush()
    event.post('out', {class = 'user', width = dx, height = dy})
end)
