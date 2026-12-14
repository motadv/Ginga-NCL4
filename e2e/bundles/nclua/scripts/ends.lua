local report = require('report')
event.register(report)
-- One second after its start, the script ends its own presentation (A.4.5 p.187, D.5.5 p.386).
event.register(function(evt)
    if evt.action == 'start' then
        event.timer(1000, function()
            event.post('out', {class = 'ncl', type = 'presentation', action = 'stop'})
        end)
    end
end, 'ncl', 'presentation')
