-- Writes every event it hears but those on heard into heard, as type/action/label-or-name/value separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.name == 'heard' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name or '') .. '/' .. (evt.value or '')
  event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=heard})
  event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
end)
-- total is an attribute the set of total never reaches: the assessment reads 14.
total = 14
