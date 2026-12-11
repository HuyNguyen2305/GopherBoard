# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

The owner and their college friends, at home, on a laptop, for a relaxed game night. Today each person plays alone against an AI; later friends play each other. The owner is also learning Go concurrency, so the app doubles as a visible demonstration of it.

## Product Purpose

A small web "board game club house". It plays chess and checkers against an AI and is built to take more games later. Success: a game feels like sitting at a real table, and you can see why the AI and the engine rate each move the way they do.

## Positioning

While it is your turn, goroutines score every move you could play in parallel, and the best four appear as small boards with their scores, updating live. A neighbouring chess site shows one evaluation bar; this shows the options themselves.

## Operating Context

One board at a time, long sessions, repeated moves, keyboard and mouse. The AI answers about one second after your move. Games are kept per game ID in the URL; there is no login.

## Capabilities and Constraints

- Chess (Stockfish) and checkers (own Go minimax). Click a piece to see legal moves (dot = move, ring = capture), or drag.
- A shelf of four boards shows the human's best-scored options; checkers is not on the shelf yet.
- Undecided: friend-versus-friend seats and names, more games, a promotion picker (always a queen today).
- Stack: React + Vite + plain CSS, existing codebase.

## Brand Commitments

Warm board-game club house, classic not modern. Burgundy is the chosen colour (explicit user choice). The Viking theme was tried and dropped on purpose. Name: GopherBoard. The user disliked "everything in panels and only buttons".

## Evidence on Hand

No user data, testimonials or screenshots exist; do not invent any. Stockfish and the game rules are real; the scores shown are real engine output.

## Product Principles

- The board is the hero; everything else serves reading it.
- Show the engine's work honestly: real scores, real options, no fake loading.
- Make room for more games without redesigning the page.
- Classic and warm over clever.

## Accessibility & Inclusion

Keyboard operable where the board library allows (checkers yes, chess not yet); state never carried by colour alone (dot versus ring); respect reduced motion; text contrast 4.5:1.
