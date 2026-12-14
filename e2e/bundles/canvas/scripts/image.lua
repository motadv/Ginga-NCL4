-- On its start, makes a canvas from IMAGE 1, its path relative to this script's src, composes it at half
-- size on a gray card, and posts the image's size (D.4.3 p.365, D.4.4 p.372, ADR nclua).
event.register(function(evt)
    if evt.class ~= 'ncl' or evt.type ~= 'presentation' or evt.action ~= 'start' or evt.label ~= '' then
        return
    end
    local img = assert(canvas:new('../shared/image-1.png'))
    local iw, ih = img:attrSize()
    img:attrScale(iw / 2, true)
    canvas:attrColor('gray')
    canvas:clear()
    canvas:compose(40, 10, img)
    canvas:flush()
    event.post('out', {class = 'user', image = iw .. 'x' .. ih})
end)
