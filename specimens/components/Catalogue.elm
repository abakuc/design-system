port module Catalogue exposing (main)

import Abakuc.Grid as Grid
import Browser
import Dict
import String


port inspect : String -> Cmd msg


type Msg
    = Change String (Grid.Filter -> Grid.Filter)
    | Open String String


row number =
    let
        day =
            "2026-12-" ++ String.padLeft 2 '0' (String.fromInt (20 - number))

        topic =
            [ "Quarterly review", "Supplier statement", "Access request", "Expense report", "Budget revision", "Settlement report" ]
                |> List.drop (modBy 6 (number - 1))
                |> List.head
                |> Maybe.withDefault ""

        status =
            if modBy 3 number == 1 then
                "In review"

            else
                "Complete"

        ref =
            "REV-" ++ String.fromInt (1050 - number)

        instant =
            day ++ "T12:00:00.000Z"

        fields =
            [ ref, topic, day ++ " 12:00", status ]
    in
    Grid.Row ref instant fields status (String.join " " fields)


main =
    Browser.element
        { init = \() -> ( { filters = Dict.empty, snapshot = { today = "2026-12-19", week = "2026-12-13", month = "2026-11-20" } }, Cmd.none )
        , view = \model ->
            Grid.viewAt "2026-12-19T12:30:00.000Z"
                { change = Change, invoke = Open, numeric = [], pending = (==) "In review" }
                model
                (Grid.Grid "Reviews" "inspect" [ "Reference", "Document", "Date (UTC)", "Status" ] True (List.map row (List.range 1 18)))
        , update = \msg model ->
            case msg of
                Open _ ref ->
                    ( model, inspect ref )

                Change key apply ->
                    ( { model | filters = Dict.update key (Maybe.withDefault Grid.emptyFilter >> apply >> Just) model.filters }, Cmd.none )
        , subscriptions = always Sub.none
        }
