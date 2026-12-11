# ASC Virtual Machine API
An internal engineering team wants to manage its virtual machines (VMs) without
asking the infrastructure team to handle every request. You've been asked to
build a small HTTP API for common VM operations.

## The goal
Today you'll pair with an interviewer to build features for the API. You don't
need to finish every story. Focus on the quality of what you build and how you
work together: talk through your thinking, ask questions, and explain trade-offs.

## Starting point
The Go project includes a stub `VMService` that can create, look up, start, and
stop VMs. There are no HTTP endpoints yet. The stub doesn't persist changes and
can return a temporary unavailability error even when a request is valid. You
don't need a real VM or cloud account for this exercise.

## User stories
- As an engineer, I want to create a VM with a name so I can set up an environment for my work.
- As an engineer, I want to look up a VM by ID so I can see its name and current status.
- As an engineer, I want to start a stopped VM so I can use it when I need it.
- As an engineer, I want to stop a running VM when I'm done with it so it doesn't keep using resources.

## Feedback
After the pairing session, we'd like to hear your thoughts on the shape of this
interview. This interview is equally for you to see if you'd like to work with
us, as it is for us to see if we'd like to work with you. We're always looking
to improve our process, so any feedback is welcome.
