-- On its start, draws a yellow bar at the left of a navy card; 1 s later it slides the bar to the right,
-- 20 px per event.timer callback every 30 ms, flushing each step (D.5.2 p.383, D.4.6 p.379).
local x = 20

local function draw()
    canvas:attrColor('navy')
    canvas:clear()
    canvas:attrColor('yellow')
    canvas:drawRect('fill', x, 20, 40, 60)
    canvas:flush()
end

local function step()
    x = x + 20
    draw()
    if x < 340 then
        event.timer(30, step)
    end
end

event.register(function(evt)
    if evt.class ~= 'ncl' or evt.type ~= 'presentation' or evt.action ~= 'start' or evt.label ~= '' then
        return
    end
    draw()
    event.timer(1000, step)
end)
