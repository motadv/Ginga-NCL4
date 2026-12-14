-- On its start, the script reads settings.user.greeting (D.6 p.416) and posts it as an attribution of its
-- greeting property, started then stopped (D.5.5 p.386). It keeps no global named greeting, which an
-- assessment would call before the property's value (A.4.5 p.188).
event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        local greeting = settings.user.greeting
        event.post('out', {class = 'ncl', type = 'attribution', name = 'greeting', action = 'start', value = greeting})
        event.post('out', {class = 'ncl', type = 'attribution', name = 'greeting', action = 'stop'})
    end
end, 'ncl')
