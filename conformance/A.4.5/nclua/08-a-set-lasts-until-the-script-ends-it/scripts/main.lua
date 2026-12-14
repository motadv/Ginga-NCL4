-- Writes every event it hears but those on heard into heard, as type/action/label-or-name/value separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.name == 'heard' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name or '') .. '/' .. (evt.value or '')
  event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=heard})
  event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
end)
-- Ends score's attribution when it is set to 9.
event.register(function(evt)
  if evt.type == 'attribution' and evt.name == 'score' and evt.value == '9' then
    event.post('out', {class='ncl', type='attribution', name='score', action='stop'})
  end
end)
