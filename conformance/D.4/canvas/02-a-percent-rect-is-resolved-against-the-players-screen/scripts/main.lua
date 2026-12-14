-- Writes what canvas is on its start into its seen property: its size, or nil.
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.type == 'attribution' or evt.action ~= 'start' or evt.label ~= '' then return end
  local seen = 'nil'
  if canvas ~= nil then
    local w, h = canvas:attrSize()
    seen = w .. 'x' .. h
    canvas:attrColor('red')
    canvas:drawRect('fill', 0, 0, w, h)
    canvas:flush()
  end
  event.post('out', {class='ncl', type='attribution', action='start', name='seen', value=seen})
  event.post('out', {class='ncl', type='attribution', action='stop', name='seen', value=seen})
end)
