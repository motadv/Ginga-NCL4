-- On a set of go, posts pauseDocument then resumeDocument.
event.register(function(evt)
  if evt.type == 'attribution' and evt.name == 'go' and evt.action == 'start' then
    event.post({class='edit', command='pauseDocument'})
    event.post({class='edit', command='resumeDocument'})
  end
end)
