-- On its start, the script moves red down by a setPropertyValue edit, which the Engine applies to the
-- presentation only (ABNT NBR 25608 D.5.6 p.386, A.3.22.2 p.175 Table A.38, ADR editing).
event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        event.post('out', {class = 'edit', command = 'setPropertyValue', nodeId = 'red', propertyId = 'top', value = '55%'})
    end
end, 'ncl')
