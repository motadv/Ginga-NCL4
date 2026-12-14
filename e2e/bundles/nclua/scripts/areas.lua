local report = require('report')
event.register(report)

-- total is a section of code: a link's assessment calls it, and only the script knows it (A.4.5 p.188).
function total()
    return 7 * 2
end

event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and evt.label == 'menu' then
        -- Half a second after menu starts, the script ends it (A.4.5 p.187).
        event.timer(500, function()
            event.post('out', {class = 'ncl', type = 'presentation', label = 'menu', action = 'stop'})
        end)
    elseif evt.type == 'presentation' and evt.action == 'start' and evt.label == '' then
        -- The script starts its own game area (A.4.5 p.187).
        event.post('out', {class = 'ncl', type = 'presentation', label = 'game', action = 'start'})
    elseif evt.type == 'attribution' and evt.action == 'start' and evt.name == 'score' then
        -- The script ends the attribution a set began (A.4.2.6 p.183, ADR nclua).
        event.post('out', {class = 'ncl', type = 'attribution', name = 'score', action = 'stop'})
    end
end, 'ncl')
