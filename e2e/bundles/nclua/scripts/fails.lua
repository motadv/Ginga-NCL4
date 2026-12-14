-- An uncaught error aborts the object (D.3.2 p.362, Conformance D.3/lua-state).
event.register(function(evt)
    error('fails on purpose')
end)
