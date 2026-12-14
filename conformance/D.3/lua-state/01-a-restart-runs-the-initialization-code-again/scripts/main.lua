-- Counts the presentation starts this Lua state has heard, and writes the count into heard.
local starts = 0
event.register(function(evt)
  if evt.class == 'ncl' and evt.type == 'presentation' and evt.action == 'start' then
    starts = starts + 1
    event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=tostring(starts)})
    event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
  end
end)
