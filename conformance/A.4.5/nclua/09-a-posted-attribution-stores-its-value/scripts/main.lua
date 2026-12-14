-- Writes every event it hears but those on heard into heard, as type/action/label-or-name/value separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.name == 'heard' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name or '') .. '/' .. (evt.value or '')
  event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=heard})
  event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
end)
-- On its start, sets score to 42 and ends the attribution.
event.register(function(evt)
  if evt.type == 'presentation' and evt.label == '' and evt.action == 'start' then
    event.post('out', {class='ncl', type='attribution', name='score', action='start', value='42'})
    event.post('out', {class='ncl', type='attribution', name='score', action='stop'})
  end
end)
