-- Writes every event it hears but those on heard into heard, as type/action/label-or-name/value separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.name == 'heard' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name or '') .. '/' .. (evt.value or '')
  event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=heard})
  event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
end)
-- Posts menu's start on its own start, and menu's stop on a set of score.
event.register(function(evt)
  if evt.type == 'presentation' and evt.label == '' and evt.action == 'start' then
    event.post('out', {class='ncl', type='presentation', label='menu', action='start'})
  elseif evt.type == 'attribution' and evt.name == 'score' then
    event.post('out', {class='ncl', type='presentation', label='menu', action='stop'})
  end
end)
