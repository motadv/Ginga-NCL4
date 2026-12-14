-- On each set of probe, measures a text under pcall and writes answered, or the read's error message without its position, into read.
event.register(function(evt)
  if evt.class ~= 'ncl' or evt.type ~= 'attribution' or evt.name ~= 'probe' then return end
  local ok, err = pcall(function() return assert(canvas:measureText('X')) end)
  event.post('out', {class='ncl', type='attribution', action='start', name='read', value=ok and 'answered' or tostring(err):match('([^:]+)$'):gsub('^ ', '')})
  event.post('out', {class='ncl', type='attribution', action='stop', name='read'})
end)
