-- Writes every key event it hears into its heard property, as type/key separated by spaces.
local heard = ''
event.register(function(evt)
  if evt.class ~= 'key' then return end
  heard = (heard == '' and '' or heard .. ' ') .. evt.type .. '/' .. evt.key
  event.post('out', {class='ncl', type='attribution', action='start', name='heard', value=heard})
  event.post('out', {class='ncl', type='attribution', action='stop', name='heard', value=heard})
end)
