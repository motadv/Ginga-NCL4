-- On its start, posts whether it has a canvas: an object with no region has none (D.4.2 p.364).
event.register(function(evt)
    if evt.class ~= 'ncl' or evt.type ~= 'presentation' or evt.action ~= 'start' or evt.label ~= '' then
        return
    end
    event.post('out', {class = 'user', canvas = canvas == nil and 'nil' or 'present'})
end)
