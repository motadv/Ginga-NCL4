-- Writes every event it hears but those on heard into heard, as type/action/label-or-name/value separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.name == 'heard' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name or '') .. '/' .. (evt.value or '')
  event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=heard})
  event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
end)
-- On its start, posts an unknown area's start, a stop of the sleeping menu, and an unknown property's set.
event.register(function(evt)
  if evt.type == 'presentation' and evt.label == '' and evt.action == 'start' then
    event.post('out', {class='ncl', type='presentation', label='nowhere', action='start'})
    event.post('out', {class='ncl', type='presentation', label='menu', action='stop'})
    event.post('out', {class='ncl', type='attribution', name='nothing', action='start', value='1'})
  end
end)
