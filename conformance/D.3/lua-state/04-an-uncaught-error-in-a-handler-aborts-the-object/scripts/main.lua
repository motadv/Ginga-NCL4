-- Raises an error on a set of score.
event.register(function(evt)
  if evt.class == 'ncl' and evt.type == 'attribution' and evt.name == 'score' then error('no score') end
end)
