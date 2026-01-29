package agent

import (
    "errors"
    "strings"

    "github.com/playwright-community/playwright-go"
)


func ExecuteAction(page playwright.Page, action *Action) error {
    switch action.Type {
    case "click":
        return clickByText(page, action.Target)

    case "input":
        return inputByText(page, action.Target, action.Value)

    case "navigate":
        _, err := page.Goto(action.Target)
        return err

    case "done":
        return nil

    case "ask_user":
        return errors.New("user input required")

    default:
        return errors.New("unknown action type")
    }
}

func inputByText(page playwright.Page, target, value string) error {
    target = strings.ToLower(strings.TrimSpace(target))

    result, err := page.Evaluate(`(target, value) => {
        const inputs = [...document.querySelectorAll("input, textarea")];

        for (const input of inputs) {
            const label =
                input.placeholder ||
                input.name ||
                input.getAttribute("aria-label") ||
                "";

            if (label.toLowerCase().includes(target)) {
                input.scrollIntoView();
                input.focus();
                input.value = value;
                input.dispatchEvent(new Event("input", { bubbles: true }));
                return true;
            }
        }
        return false;
    }`, target, value)

    if err != nil {
        return err
    }

    if result == false {
        return errors.New("input target not found")
    }

    return nil
}

func clickByText(page playwright.Page, target string) error {
    target = strings.ToLower(strings.TrimSpace(target))

    result, err := page.Evaluate(`(target) => {
        const clickable = [
            ...document.querySelectorAll("button"),
            ...document.querySelectorAll("a")
        ];

        for (const el of clickable) {
            const text = el.innerText.trim().toLowerCase();
            if (text === target || text.includes(target)) {
                el.scrollIntoView();
                el.click();
                return true;
            }
        }
        return false;
    }`, target)

    if err != nil {
        return err
    }

    if result == false {
        return errors.New("click target not found")
    }

    return nil
}

