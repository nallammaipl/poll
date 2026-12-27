
import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import "./SharedPoll.css";

function SharedPoll() {
    const { id } = useParams();

    const [poll, setPoll] = useState(null);
    const [selectedOptions, setSelectedOptions] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [voteError, setVoteError] = useState("");
    const [voteMessage, setVoteMessage] = useState("");
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [hasVoted, setHasVoted] = useState(false);

    // Fetch shared poll
    useEffect(() => {
        async function fetchSharedPoll() {
            try {
                const response = await fetch(
                    `http://localhost:8000/api/share/${id}`
                );

                const data = await response.json();

                if (!response.ok) {
                    throw new Error(
                        data.error || "Unable to load poll"
                    );
                }

                setPoll(data);
            } catch (err) {
                setError(err.message);
            } finally {
                setLoading(false);
            }
        }

        fetchSharedPoll();
    }, [id]);

    // Handle option selection
    function handleOptionSelect(optionId) {
        setVoteError("");
        setVoteMessage("");

        setSelectedOptions((previous) => {
            if (!poll.allow_multiple) {
                return [optionId];
            }

            if (previous.includes(optionId)) {
                return previous.filter((id) => id !== optionId);
            }

            return [...previous, optionId];
        });
    }

    // Submit vote to backend
    async function handleVote() {
        if (selectedOptions.length === 0) {
            setVoteError("Please select at least one option.");
            return;
        }

        if (isSubmitting || hasVoted) {
            return;
        }

        setIsSubmitting(true);
        setVoteError("");
        setVoteMessage("");

        try {
            const response = await fetch(
                `http://localhost:8000/api/vote/${id}`,
                {
                    method: "POST",
                    credentials: "include",
                    headers: {
                        "Content-Type": "application/json",
                    },
                    body: JSON.stringify({
                        option_ids: selectedOptions,
                    }),
                }
            );

            const data = await response.json();

            if (!response.ok) {
                throw new Error(
                    data.error || "Unable to submit your vote."
                );
            }

            setHasVoted(true);
            setVoteMessage(
                data.message || "Vote submitted successfully!"
            );

            // Refresh poll to get updated vote counts
            const pollResponse = await fetch(
                `http://localhost:8000/api/share/${id}`
            );

            if (pollResponse.ok) {
                const updatedPoll = await pollResponse.json();
                setPoll(updatedPoll);
            }

        } catch (err) {
            setVoteError(err.message);
        } finally {
            setIsSubmitting(false);
        }
    }

    if (loading) return <p>Loading poll...</p>;
    if (error) return <p>{error}</p>;
    if (!poll) return <p>Poll not found.</p>;

    return (
        <div className="shared-page">
            <header className="shared-header">
                <h2>PulsePoll</h2>
                <span>Public Poll</span>
            </header>

            <main className="poll-card">
                <h1>{poll.question}</h1>

                <p className="poll-description">
                    {poll.allow_multiple
                        ? "Select one or more options."
                        : "Select one option."}
                </p>

                <div className="poll-options">
                    {poll.options.map((option) => {
                        const selected = selectedOptions.includes(
                            option.id
                        );

                        return (
                            <label
                                key={option.id}
                                className={`poll-option ${
                                    selected ? "selected" : ""
                                }`}
                            >
                                <input
                                    type={
                                        poll.allow_multiple
                                            ? "checkbox"
                                            : "radio"
                                    }
                                    name={`poll-option-${id}`}
                                    value={option.id}
                                    checked={selected}
                                    disabled={hasVoted || isSubmitting}
                                    onChange={() =>
                                        handleOptionSelect(option.id)
                                    }
                                />

                                <span>{option.text}</span>
                            </label>
                        );
                    })}
                </div>

                {voteError && (
                    <p className="vote-error">
                        {voteError}
                    </p>
                )}

                {voteMessage && (
                    <p className="vote-success">
                        {voteMessage}
                    </p>
                )}

                <button
                    className="vote-button"
                    onClick={handleVote}
                    disabled={
                        selectedOptions.length === 0 ||
                        isSubmitting ||
                        hasVoted
                    }
                >
                    {isSubmitting
                        ? "Submitting..."
                        : hasVoted
                        ? "Vote Submitted"
                        : "Cast Vote"}
                </button>

                <p className="poll-footer">
                    Powered by PulsePoll
                </p>
            </main>
        </div>
    );
}

export default SharedPoll;
