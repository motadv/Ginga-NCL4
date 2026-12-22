package boundary

// A message one Kernel module sends another is exactly one of these, so its type says what it is (ADR kernel-and-shell).
type (
	DomainEvent interface {
		Request
		domainEvent()
	}
	RequestToOwner interface {
		Request
		requestToOwner()
	}
	Answer interface {
		Request
		answer()
	}
)

func (Transitioned) domainEvent()         {}
func (TransitionRecorded) domainEvent()   {}
func (Settled) domainEvent()              {}
func (Diagnosed) domainEvent()            {}
func (ActionInstructed) domainEvent()     {}
func (CascadeEnded) domainEvent()         {}
func (ActionDerived) domainEvent()        {}
func (ApplicationStarted) domainEvent()   {}
func (DocumentStarted) domainEvent()      {}
func (DocumentStopping) domainEvent()     {}
func (DocumentStopped) domainEvent()      {}
func (ApplicationFinished) domainEvent()  {}
func (StructureRevised) domainEvent()     {}
func (InstanceStarted) domainEvent()      {}
func (InstancePaused) domainEvent()       {}
func (InstanceResumed) domainEvent()      {}
func (InstanceEnded) domainEvent()        {}
func (MainEventChosen) domainEvent()      {}
func (InstanceStartSettled) domainEvent() {}
func (PropertyChanged) domainEvent()      {}
func (StartShown) domainEvent()           {}
func (RuntimeChanged) domainEvent()       {}
func (PendingStartDropped) domainEvent()  {}
func (ScriptEnded) domainEvent()          {}
func (NestedDocumentEnded) domainEvent()  {}
func (PlayerLeft) domainEvent()           {}
func (CatchUpBegan) domainEvent()         {}
func (CatchUpEnded) domainEvent()         {}

// Presentation control owns a Gradual attribution's value, so it states each moment of the change; the Gradual attributions module keeps its time.
func (GradualAttributionStarted) domainEvent() {}
func (GradualAttributionPaused) domainEvent()  {}
func (GradualAttributionResumed) domainEvent() {}
func (GradualAttributionEnded) domainEvent()   {}

func (DecidePendingStart) requestToOwner()    {}
func (ActOnPreparation) requestToOwner()      {}
func (HoldBodyStart) requestToOwner()         {}
func (RunCatchUp) requestToOwner()            {}
func (RouteRemoteAction) requestToOwner()     {}
func (SeekContent) requestToOwner()           {}
func (SetContentRepetitions) requestToOwner() {}
func (SetNestedProperty) requestToOwner()     {}

// Display hold owns each Pending start, so what its START names and the code areas it carries are asked of it.
func (NotePendingStartOccurrence) requestToOwner() {}
func (JoinPendingStartArea) requestToOwner()       {}

// Preparation owns what each media holds prepared, so completing or releasing it is asked of it (A.4.2.10 p.184).
func (CompletePreparation) requestToOwner() {}
func (ReleasePreparations) requestToOwner() {}

// The NCLua bridge owns the script, and only a set no attribution transition followed needs asking; a transition says the rest.
func (PostScriptAttribution) requestToOwner() {}

// Presentation control owns the value a change reaches, so ending it when its duration is up is asked of it (A.4.2.6 p.182).
func (EndGradualAttribution) requestToOwner() {}

func (EditSettled) answer() {}
